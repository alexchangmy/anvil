package http_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	outboundcapture "github.com/alexchangmy/anvil/httpclient/capture"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
	"github.com/alexchangmy/anvil/testkit"
	"github.com/alexchangmy/anvil/value"
	webhookcapture "github.com/alexchangmy/anvil/webhook/capture"
)

// sessionLookupBackend resolves exactly one stored session; every other method
// is absent, so a call outside the lookup fails loudly.
type sessionLookupBackend struct {
	session.Backend
	record func(address session.Address, hash session.Digest) (session.Record, error)
}

func (b sessionLookupBackend) Lookup(_ context.Context, address session.Address, hash session.Digest, _ bool) (value.Optional[session.Record], error) {
	record, err := b.record(address, hash)
	return value.Set(record), err
}

// sessionGuardBinding builds a session-backed guard whose one stored session
// belongs to authAccount 7; the returned secret is its cookie value. The
// registry also carries the given registrations, for rules that name permissions.
func sessionGuardBinding(t *testing.T, registrations ...auth.Registration) (anvilhttp.GuardBinding[authAccount], *anvilhttp.BrowserSessions[authAccount, int64], secret.String) {
	t.Helper()
	token := secret.New(strings.Repeat("A", session.EncodedSecretBytes))
	backend := sessionLookupBackend{record: func(address session.Address, hash session.Digest) (session.Record, error) {
		id, err := model.NewIDAt[session.Record](time.Now())
		if err != nil {
			return session.Record{}, err
		}
		subject, err := authAccount{ID: 7}.reference().Identity()
		if err != nil {
			return session.Record{}, err
		}
		return session.Creation{ID: id, Subject: subject, Hash: hash, Assurance: auth.Authenticated, Lifetime: session.Lifetime{Idle: 10 * time.Minute, Absolute: 20 * time.Minute}, Maximum: 2, PendingMaximum: 1, Limit: auth.EvictOldest}.At(address, time.Now())
	}}
	store, err := session.NewStore(backend, session.DefaultConfig(keyspace.Namespace{Application: "http-session-rule", Environment: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	provider := auth.DefineProvider("rule.accounts", (authAccount{}).reference(), func(_ context.Context, id int64) (value.Optional[authAccount], error) {
		return value.Set(authAccount{ID: id, Enabled: true}), nil
	}, func(_ context.Context, a authAccount) (bool, error) { return a.Enabled, nil })
	sessions, err := session.New(store, "rule.web", provider, "rule.cookie")
	if err != nil {
		t.Fatal(err)
	}
	registry, err := auth.NewRegistry(auth.DefaultConfig(), append([]auth.Registration{sessions.Guard().Registration()}, registrations...)...)
	if err != nil {
		t.Fatal(err)
	}
	web, err := anvilhttp.NewBrowserSessions(registry, sessions, anvilhttp.DefaultBrowserSessionConfig())
	if err != nil {
		t.Fatal(err)
	}
	return authBinding(t, web.Authentication(), web.Guard()), web, token
}

func TestSessionGuardKeepsAnyActorOnEveryMethodAndServesTheSession(t *testing.T) {
	binding, _, token := sessionGuardBinding(t)
	methods := []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.POST, anvilhttp.PUT, anvilhttp.PATCH, anvilhttp.DELETE}
	for _, method := range methods {
		t.Run(string(method), func(t *testing.T) {
			var served authAccount
			endpoint := anvilhttp.Authenticated(browserEndpoint("/rule", method, anvilhttp.Guarded), binding, binding.AnyActor())
			if err := anvilhttp.ValidateAuthenticated(endpoint); err != nil {
				t.Fatal(err)
			}
			if method == anvilhttp.HEAD {
				return
			}
			registration := endpoint.Handle(func(_ context.Context, actor authAccount, _ authInput) (anvilhttp.NoContent, error) {
				served = actor
				return anvilhttp.NoContent{}, nil
			})
			router := newAuthRouter(t, registration)
			request := httptest.NewRequest(string(method), "https://app.test/rule", nil)
			request.Header.Set("Sec-Fetch-Site", "same-origin")
			request.AddCookie(&http.Cookie{Name: string(anvilhttp.DefaultBrowserSessionConfig().Cookie), Value: token.Reveal()})
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusNoContent || served.ID != 7 {
				t.Fatal(recorder.Code, recorder.Body.String(), served)
			}
		})
	}
}

func TestSessionGuardRefusesAnyActorSigningOutOnEveryMethod(t *testing.T) {
	binding, _, _ := sessionGuardBinding(t)
	const want = "binding.AnyActorSigningOut() is for a guard whose credentials carry scopes: this guard's sessions carry none, use binding.AnyActor()"
	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.POST, anvilhttp.PUT, anvilhttp.PATCH, anvilhttp.DELETE} {
		err := anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(browserEndpoint("/rule", method, anvilhttp.Guarded), binding, binding.AnyActorSigningOut()))
		prefix := string(method) + " /rule (rule): invalid: "
		if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), prefix+want) {
			t.Fatal(method, err)
		}
	}
}

// A guard built by token.New carries scope grants, so an open write is refused and signing out is accepted.
func TestTokenGuardRefusesOpenWritesAndAcceptsSigningOut(t *testing.T) {
	store, err := token.NewStore(tokenWireBackend{now: testkit.NewClock(time.Now())}, token.DefaultConfig(keyspace.Namespace{Application: "http-token-rule", Environment: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	provider := auth.DefineProvider("rule.accounts", (authAccount{}).reference(), func(_ context.Context, id int64) (value.Optional[authAccount], error) {
		return value.Set(authAccount{ID: id, Enabled: true}), nil
	}, func(_ context.Context, a authAccount) (bool, error) { return a.Enabled, nil })
	tokens, err := token.New(store, "rule.api", provider, "rule.bearer", auth.AccessScopes[authAccount]{})
	if err != nil {
		t.Fatal(err)
	}
	registry, err := auth.NewRegistry(auth.DefaultConfig(), tokens.Guard().Registration())
	if err != nil {
		t.Fatal(err)
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("rule.bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, tokens.Guard())
	endpoint := func(method anvilhttp.Method, rule anvilhttp.AccessRule[authAccount]) error {
		return anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(browserEndpoint("/rule", method, anvilhttp.Guarded), binding, rule))
	}
	for _, method := range []anvilhttp.Method{anvilhttp.POST, anvilhttp.PUT, anvilhttp.PATCH, anvilhttp.DELETE} {
		if err := endpoint(method, binding.AnyActor()); err == nil || !strings.Contains(err.Error(), "binding.AnyActor() opens a state-changing route to a token of any scope") {
			t.Fatal(method, "open write registered", err)
		}
		if err := endpoint(method, binding.AnyActorSigningOut()); err != nil {
			t.Fatal(method, err)
		}
	}
	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.OPTIONS} {
		if err := endpoint(method, binding.AnyActor()); err != nil {
			t.Fatal(method, err)
		}
		if err := endpoint(method, binding.AnyActorSigningOut()); err == nil || !strings.Contains(err.Error(), "use binding.AnyActor() for a read or non-state-changing route") {
			t.Fatal(method, "signing-out read registered", err)
		}
	}
}

const sessionScopeRefusal = "http.Scopes(...) is for a guard whose credentials carry scopes: this guard's sessions carry none, name http.Permissions(...) or use binding.AnyActor()"

func TestSessionGuardRefusesScopesOnEveryMethodAndRuleForm(t *testing.T) {
	permission := scopelessPermission()
	binding, _, _ := sessionGuardBinding(t, permission.Registration())
	scopes := alternativeScopes(t, "editorial.write")

	rules := map[string]anvilhttp.AccessRule[authAccount]{
		"all-of-scopes":                 anvilhttp.AllOf(anvilhttp.Scopes(scopes)),
		"all-of-scopes-and-permissions": anvilhttp.AllOf(anvilhttp.Scopes(scopes), anvilhttp.Permissions(permission)),
		"any-of-scoped-then-permission": anvilhttp.AnyOf(anvilhttp.AllOf(anvilhttp.Scopes(scopes)), anvilhttp.AllOf(anvilhttp.Permissions(permission))),
		"any-of-permission-then-scoped": anvilhttp.AnyOf(anvilhttp.AllOf(anvilhttp.Permissions(permission)), anvilhttp.AllOf(anvilhttp.Scopes(scopes))),
	}

	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.POST, anvilhttp.PUT, anvilhttp.PATCH, anvilhttp.DELETE} {
		for name, rule := range rules {
			t.Run(fmt.Sprintf("%s/%s", method, name), func(t *testing.T) {
				endpoint := browserEndpoint("/rule", method, anvilhttp.Guarded)
				err := anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(endpoint, binding, rule))
				located := fmt.Sprintf("%s /rule (rule): invalid: %s", method, sessionScopeRefusal)
				if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), located) {
					t.Fatalf("want %q, got %v", located, err)
				}
				if _, err := anvilhttp.NewRouter(anvilhttp.Authenticated(endpoint, binding, rule).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
					return anvilhttp.NoContent{}, nil
				})); err == nil {
					t.Fatal("route naming scopes on session guard registered")
				}
			})
		}
	}

	// AllOf(Permissions) and AnyActor() register on every method of a session guard.
	validRules := map[string]anvilhttp.AccessRule[authAccount]{
		"all-of-permissions": anvilhttp.AllOf(anvilhttp.Permissions(permission)),
		"any-actor":          binding.AnyActor(),
	}
	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.POST, anvilhttp.PUT, anvilhttp.PATCH, anvilhttp.DELETE} {
		for name, rule := range validRules {
			t.Run(fmt.Sprintf("valid/%s/%s", method, name), func(t *testing.T) {
				endpoint := browserEndpoint("/rule", method, anvilhttp.Guarded)
				if err := anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(endpoint, binding, rule)); err != nil {
					t.Fatalf("%s with %s was rejected: %v", method, name, err)
				}
			})
		}
	}
}

func TestUndefinedGuardKeepsUndefinedGuardRefusalWhenNamingScopes(t *testing.T) {
	var zero anvilhttp.GuardBinding[authAccount]
	scopes := alternativeScopes(t, "editorial.write")
	rule := anvilhttp.AllOf(anvilhttp.Scopes(scopes))
	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.POST} {
		t.Run(string(method), func(t *testing.T) {
			endpoint := browserEndpoint("/rule", method, anvilhttp.Guarded)
			err := anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(endpoint, zero, rule))
			if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), "HTTP authentication requires an adapter") || strings.Contains(err.Error(), "http.Scopes(...) is for a guard") {
				t.Fatalf("undefined guard returned %v", err)
			}
		})
	}
}

func TestSessionGuardRefusesScopesAcrossRegistrationPaths(t *testing.T) {
	permission := scopelessPermission()
	binding, _, _ := sessionGuardBinding(t, permission.Registration())
	scopes := alternativeScopes(t, "editorial.write")
	rule := anvilhttp.AllOf(anvilhttp.Scopes(scopes))

	// 1. Raw route
	t.Run("raw-route", func(t *testing.T) {
		route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "raw.action", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/raw/action"))
		err := anvilhttp.ValidateAuthenticatedRoute(anvilhttp.RouteAuthenticated(route, binding, rule))
		want := "GET /raw/action (raw.action): invalid: " + sessionScopeRefusal
		if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("raw route: want %q, got %v", want, err)
		}
	})

	// 2. Paginated endpoint
	t.Run("pagination", func(t *testing.T) {
		pageRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "page.list", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/page/list"))
		pageEndpoint := pagination.DefineNumbered(pageRoute, anvilhttp.EmptyQuery(), webhookcapture.CapturedRequestJSON(), pagination.DefaultConfig())
		paginated := pagination.Authenticated(pageEndpoint, binding, rule)
		err := pagination.ValidateAuthenticated(paginated)
		want := "GET /page/list (page.list): invalid: " + sessionScopeRefusal
		if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("pagination endpoint: want %q, got %v", want, err)
		}
	})

	// 3. Capture viewers (webhook and outbound capture)
	group := anvilhttp.DefineScope("/developer", "developer")
	viewers := map[string]func(anvilhttp.AccessRule[authAccount]) ([]anvilhttp.RouteRegistration, error){
		"webhook-captures": func(r anvilhttp.AccessRule[authAccount]) ([]anvilhttp.RouteRegistration, error) {
			return webhookcapture.Routes(group, &webhookcapture.Store{}, binding, r)
		},
		"outbound-captures": func(r anvilhttp.AccessRule[authAccount]) ([]anvilhttp.RouteRegistration, error) {
			return outboundcapture.Routes(group, &outboundcapture.Store{}, binding, r)
		},
	}
	for name, routes := range viewers {
		t.Run(name, func(t *testing.T) {
			_, err := routes(rule)
			want := "GET /developer/" + name + " (developer." + name + ".list): invalid: " + sessionScopeRefusal
			if !errors.Is(err, fault.Invalid) || err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("%s: want %q, got %v", name, want, err)
			}
		})
	}
}
