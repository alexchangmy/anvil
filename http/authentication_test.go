package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/goroutinetest"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
	"github.com/alexchangmy/anvil/value"
)

type authAccount struct {
	ID      int64
	Enabled bool
}

func (a authAccount) AnvilIdentity() (model.Identity, error) { return a.reference().Identity() }
func (a authAccount) reference() model.Reference[authAccount, int64] {
	return model.NewReference[authAccount]("auth_accounts", a.ID, codec.Signed[int64]())
}

type authInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]

func authEndpoint(access anvilhttp.Access) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent] {
	return anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "profile", Method: anvilhttp.GET, Access: access}, anvilhttp.StaticPath("/profile")), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
}
func authSetup(t *testing.T, source auth.CredentialName, loads *atomic.Int32) (*auth.Registry, auth.Guard[authAccount], auth.Policy[authAccount, int64]) {
	t.Helper()
	p := auth.DefineProvider("accounts", (authAccount{}).reference(), func(_ context.Context, id int64) (value.Optional[authAccount], error) {
		loads.Add(1)
		if id == 3 {
			return value.Optional[authAccount]{}, nil
		}
		return value.Set(authAccount{ID: id, Enabled: id != 4}), nil
	}, func(_ context.Context, a authAccount) (bool, error) { return a.Enabled, nil })
	// Named credentials carry the scopes the state-changing test routes name;
	// "unscoped" issues an unscoped proof (no grants) for token ceiling checks.
	granted := alternativeScopes(t, "forms.submit", "profile.write", "pipeline.write")
	strategy := auth.DefineStrategy(source, func(_ context.Context, credential secret.String) (value.Optional[auth.Proof[authAccount, int64]], error) {
		state := auth.Authenticated
		id := int64(1)
		switch credential.Reveal() {
		case "valid":
		case "unscoped":
			p, err := auth.NewProof(authAccount{ID: id}.reference(), state)
			return value.Set(p), err
		case "other":
			id = 2
		case "deleted":
			id = 3
		case "disabled":
			id = 4
		case "pending":
			state = auth.PendingMFA
		default:
			return value.Optional[auth.Proof[authAccount, int64]]{}, nil
		}
		p, err := auth.NewScopedProof(authAccount{ID: id}.reference(), state, granted)
		return value.Set(p), err
	})
	guard := auth.DefineGuard("api", p, strategy)
	policy := auth.DefinePolicy("profile.read", func(_ context.Context, a authAccount, resource int64) (bool, error) { return a.ID == resource, nil })
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration(), policy.Registration())
	if err != nil {
		t.Fatal(err)
	}
	return registry, guard, policy
}

// authBinding binds guard to authentication, failing the test on a refusal.
func authBinding[M any](t *testing.T, authentication *anvilhttp.Authentication, guard auth.Guard[M]) anvilhttp.GuardBinding[M] {
	t.Helper()
	binding, err := anvilhttp.BindGuard(authentication, guard)
	if err != nil {
		t.Fatal(err)
	}
	return binding
}
func newAuthRouter(t *testing.T, registration anvilhttp.RouteRegistration) *anvilhttp.Router {
	t.Helper()
	r, err := anvilhttp.NewRouter(registration)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func authServe(h http.Handler, headers []string) *httptest.ResponseRecorder {
	request := httptest.NewRequest("GET", "/profile", nil)
	for _, header := range headers {
		request.Header.Add("Authorization", header)
	}
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)
	return recorder
}

func TestHTTPAuthenticationSuppliesModelOnceAndIsolatesRequests(t *testing.T) {
	var loads atomic.Int32
	registry, guard, policy := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	endpoint := anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor())
	var contexts []context.Context
	router := newAuthRouter(t, endpoint.Handle(func(ctx context.Context, subject authAccount, _ authInput) (anvilhttp.NoContent, error) {
		contexts = append(contexts, ctx)
		if info, ok := anvilhttp.MatchedRoute(ctx); !ok || info.Access != anvilhttp.Guarded || info.Authentication == nil || info.Authentication.Guard != guard.Name() {
			t.Error("lost guard metadata")
		}
		if err := policy.Authorize(ctx, guard, subject.ID); err != nil {
			return anvilhttp.NoContent{}, err
		}
		again, err := guard.Require(ctx)
		if err != nil || again != subject {
			t.Error("model not reused", err)
		}
		return anvilhttp.NoContent{}, nil
	}))
	for _, token := range []string{"valid", "other", "valid"} {
		if w := authServe(router, []string{"Bearer " + token}); w.Code != 204 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if loads.Load() != 3 {
		t.Fatal("expected one model load per request", loads.Load())
	}
	for _, ctx := range contexts {
		if _, err := guard.Require(context.WithoutCancel(ctx)); err == nil {
			t.Fatal("handler retained authority after request")
		}
	}
	info, err := anvilhttp.InspectAuthenticated(endpoint)
	if err != nil || info.Route.Authentication == nil || info.Route.Access != anvilhttp.Guarded {
		t.Fatal(info, err)
	}
	if info.Response != nil || info.Body != nil {
		t.Fatal("stored model became wire DTO")
	}
	info.Route.Authentication.Guard = "changed"
	if router.Routes()[0].Authentication.Guard != "api" {
		t.Fatal("mutable authentication metadata")
	}
	catalog := router.ErrorDefinitions()
	found := false
	for _, definition := range catalog {
		if definition.Code == anvilhttp.MFARequired {
			found = true
		}
	}
	if !found {
		t.Fatal("MFA error absent from shared contracts")
	}
}

func TestHTTPAuthenticationFailureContractsBeforeHandler(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	var handled atomic.Int32
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		handled.Add(1)
		return anvilhttp.NoContent{}, nil
	}))
	for _, test := range []struct {
		name    string
		headers []string
		code    anvilhttp.ErrorCode
	}{
		{"missing", nil, anvilhttp.Unauthenticated},
		{"invalid", []string{"Bearer private-value"}, anvilhttp.Unauthenticated},
		{"duplicate", []string{"Bearer valid", "Bearer valid"}, anvilhttp.Unauthenticated},
		{"empty", []string{"Bearer "}, anvilhttp.Unauthenticated},
		{"wrong-scheme", []string{"Basic valid"}, anvilhttp.Unauthenticated},
		{"whitespace", []string{"Bearer valid other"}, anvilhttp.Unauthenticated},
		{"padding", []string{"Bearer valid=other"}, anvilhttp.Unauthenticated},
		{"padding-only", []string{"Bearer ==="}, anvilhttp.Unauthenticated},
		{"oversize", []string{"Bearer " + strings.Repeat("x", auth.MaxCredentialBytes+1)}, anvilhttp.Unauthenticated},
		{"deleted", []string{"Bearer deleted"}, anvilhttp.Unauthenticated},
		{"disabled", []string{"Bearer disabled"}, anvilhttp.Unauthenticated},
		{"pending", []string{"Bearer pending"}, anvilhttp.MFARequired},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := authServe(router, test.headers)
			var body anvilhttp.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Code == anvilhttp.Unauthenticated && w.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("missing bearer challenge")
			}
			if body.Code != test.code || w.Code != body.Status || strings.Contains(w.Body.String(), "private") {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	if handled.Load() != 0 {
		t.Fatal("failure reached domain handler")
	}
	if loads.Load() != 2 {
		t.Fatal("invalid/pending input loaded models", loads.Load())
	}
}

func TestHTTPOptionalAuthenticationRejectsInvalidCredentials(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	var present []bool
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.OptionallyAuthenticated(authEndpoint(anvilhttp.Public), binding).Handle(func(_ context.Context, subject value.Optional[authAccount], _ authInput) (anvilhttp.NoContent, error) {
		present = append(present, subject.IsSet())
		return anvilhttp.NoContent{}, nil
	}))
	for _, test := range []struct {
		headers []string
		status  int
	}{{nil, 204}, {[]string{"bearer   valid"}, 204}, {[]string{"Bearer invalid"}, 401}, {[]string{"Bearer pending"}, 403}} {
		w := authServe(router, test.headers)
		if w.Code != test.status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if len(present) != 2 || present[0] || !present[1] {
		t.Fatal("optional authentication collapsed failures", present)
	}
	info := router.Routes()[0]
	if info.Access != anvilhttp.Public || info.Authentication == nil || !info.Authentication.Optional {
		t.Fatal(info)
	}
}

func TestHTTPGuardedRegistrationCannotBypassTypedAdapter(t *testing.T) {
	endpoint := authEndpoint(anvilhttp.Guarded)
	if _, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, authInput) (anvilhttp.NoContent, error) { return anvilhttp.NoContent{}, nil })); !errors.Is(err, fault.Invalid) {
		t.Fatal("unbound endpoint served", err)
	}
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "raw", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/raw"))
	if _, err := anvilhttp.NewRouter(anvilhttp.HandleRaw(route, func(http.ResponseWriter, *http.Request, anvilhttp.NoPath) {})); !errors.Is(err, fault.Invalid) {
		t.Fatal("unbound raw route served", err)
	}
	if _, err := endpoint.URL(t.Context(), anvilhttp.NoPath{}, anvilhttp.NoQuery{}); err != nil {
		t.Fatal("guarded URL construction required runtime", err)
	}
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("other"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	for name, err := range map[string]error{
		"public endpoint":       anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(authEndpoint(anvilhttp.Public), binding, binding.AnyActor())),
		"optional on guarded":   anvilhttp.ValidateOptional(anvilhttp.OptionallyAuthenticated(endpoint, binding)),
		"zero binding":          anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(endpoint, anvilhttp.GuardBinding[authAccount]{}, binding.AnyActor())),
		"zero optional binding": anvilhttp.ValidateOptional(anvilhttp.OptionallyAuthenticated(authEndpoint(anvilhttp.Public), anvilhttp.GuardBinding[authAccount]{})),
	} {
		if err == nil {
			t.Fatal(name, "accepted")
		}
	}
	// Binding refuses a mismatched or missing authentication before any route exists.
	if _, err := anvilhttp.BindGuard(wrong, guard); err == nil {
		t.Fatal("authentication without the guard's credential source bound")
	}
	if _, err := anvilhttp.BindGuard(nil, guard); err == nil {
		t.Fatal("nil authentication bound")
	}
	if _, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("same"), anvilhttp.BearerCredential("same")); !errors.Is(err, fault.Duplicate) {
		t.Fatal(err)
	}
	if _, err := anvilhttp.NewAuthentication(registry, anvilhttp.CredentialSource{}); err == nil {
		t.Fatal("zero source accepted")
	}
}

func TestCookieCredentialsReuseBoundedTypedCookieParser(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "session", &loads)
	cookie := anvilhttp.DefineCookie("session", anvilhttp.SecretCookie(), anvilhttp.DefaultCookieOptions())
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.CookieCredential("session", cookie).WithoutOriginProtection())
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	for _, test := range []struct {
		header string
		status int
	}{{"session=valid", 204}, {"session=", 401}, {"session=valid; session=valid", 401}, {"session=invalid", 401}, {"other=valid", 401}} {
		r := httptest.NewRequest("GET", "/profile", nil)
		r.Header.Set("Cookie", test.header)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != test.status {
			t.Fatal(test.header, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	if err := cookie.Set(t.Context(), w, secret.New("private-secret")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Header().Get("Set-Cookie"), "session=private-secret") {
		t.Fatal("secret cookie serialized redaction instead of credential")
	}
}

type failingCookie struct{ fail func() }

func (c failingCookie) Parse(string) (secret.String, error)  { c.fail(); return secret.String{}, nil }
func (c failingCookie) Format(secret.String) (string, error) { return "", nil }

func TestCredentialSourcesIsolateOnlyTheCookieCodecOfAnApplication(t *testing.T) {
	var loads atomic.Int32
	registry, _, _ := authSetup(t, "bearer", &loads)
	r := httptest.NewRequest("GET", "/profile", nil)
	r.Header.Set("Authorization", "Bearer valid")
	r.Header.Set("Cookie", "session=valid")
	capture := func(codec anvilhttp.CookieCodec[secret.String]) func() error {
		cookie := anvilhttp.DefineCookie("session", codec, anvilhttp.DefaultCookieOptions())
		transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"), anvilhttp.CookieCredential("session", cookie).WithoutOriginProtection())
		if err != nil {
			t.Fatal(err)
		}
		return func() error { _, err := transport.CaptureCredentials(r); return err }
	}
	builtIn := capture(anvilhttp.SecretCookie())
	var failed error
	started := goroutinetest.Started(func() {
		for range 100 {
			failed = errors.Join(failed, builtIn())
		}
	})
	if failed != nil || started > 20 {
		t.Fatal("built-in credential sources started goroutines", started, failed)
	}
	for _, fail := range []func(){runtime.Goexit, func() { panic("private session") }} {
		if err := capture(failingCookie{fail})(); !errors.Is(err, fault.Internal) || strings.Contains(err.Error(), "private") {
			t.Fatal("the cookie codec of an application was not contained", err)
		}
	}
}

type pathologicalAuthError struct{ exit bool }

func (pathologicalAuthError) Error() string { return "private error" }
func (e pathologicalAuthError) Is(error) bool {
	if e.exit {
		runtime.Goexit()
	}
	panic("private error payload")
}
func TestHTTPAuthErrorClassificationOwnsCallbackFailures(t *testing.T) {
	for _, mode := range []string{"forbidden", "panic", "goexit"} {
		t.Run(mode, func(t *testing.T) {
			var loads atomic.Int32
			registry, guard, _ := authSetup(t, "bearer", &loads)
			transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
			if err != nil {
				t.Fatal(err)
			}
			binding := authBinding(t, transport, guard)
			router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
				if mode == "forbidden" {
					return anvilhttp.NoContent{}, auth.Forbidden.WithCause(errors.New("private permission"))
				}
				return anvilhttp.NoContent{}, pathologicalAuthError{exit: mode == "goexit"}
			}))
			w := authServe(router, []string{"Bearer valid"})
			want := 500
			if mode == "forbidden" {
				want = 403
			}
			if w.Code != want || strings.Contains(w.Body.String(), "private") {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
}

func TestHTTPAuthenticationRejectsURLCredentialsBeforeDecoding(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		t.Error("URL credential authenticated")
		return anvilhttp.NoContent{}, nil
	}))
	request := httptest.NewRequest("GET", "/profile?access_token=valid", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != 401 || loads.Load() != 0 {
		t.Fatal("URL credential accepted or query decoded before authentication", recorder.Code)
	}
}

func TestPublicEndpointAuthErrorsUseSharedHTTPCatalog(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{{auth.Unauthenticated, 401}, {auth.Forbidden, 403}, {auth.MFARequired, 403}, {context.Canceled, 503},
		// The credential cap is a client conflict even when a store wraps it.
		{auth.CredentialLimit, 409}, {fault.Wrap(fault.Internal, "credential operation failed", auth.CredentialLimit), 409},
		{auth.ConfirmationRequired, 403}, {auth.NewDenial("documents.archived", "Archived."), 403}} {
		route := authEndpoint(anvilhttp.Public).Handle(func(context.Context, authInput) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, test.err
		})
		w := authServe(newAuthRouter(t, route), nil)
		if w.Code != test.status {
			t.Fatal("public auth error lost contract", w.Code, w.Body.String())
		}
	}
}
func TestAuthenticationPreservesExplicitDomainError(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	declaration := anvilhttp.DefineError("account.suspended", 423, "Account suspended")
	endpoint := anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Guarded), anvilhttp.Errors(declaration))
	binding := authBinding(t, transport, guard)
	route := anvilhttp.Authenticated(endpoint, binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, declaration.WithCause(auth.Forbidden)
	})
	w := authServe(newAuthRouter(t, route), []string{"Bearer valid"})
	if w.Code != 423 {
		t.Fatal("explicit domain status overwritten", w.Code, w.Body.String())
	}
}

func TestBearerChallengeBelongsToGuardRejection(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	declared := anvilhttp.DefineError("account.locked", 401, "Account locked")
	endpoint := anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Guarded), anvilhttp.Errors(declared))
	for _, failure := range []error{declared, auth.Unauthenticated} {
		handled := 0
		router := newAuthRouter(t, anvilhttp.Authenticated(endpoint, binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
			handled++
			return anvilhttp.NoContent{}, failure
		}))
		rejected := authServe(router, []string{"Bearer expired"})
		if rejected.Code != 401 || rejected.Header().Get("WWW-Authenticate") != "Bearer" || handled != 0 {
			t.Fatal("guard rejection lost its challenge or reached the handler", rejected.Code, handled)
		}
		returned := authServe(router, []string{"Bearer valid"})
		if returned.Code != 401 || returned.Header().Get("WWW-Authenticate") != "" || handled != 1 {
			t.Fatal("handler 401 acquired a guard challenge or was not handled once", returned.Code, handled)
		}
	}
}

type cyclicAuthLookupError struct{ visits atomic.Int32 }

func (*cyclicAuthLookupError) Error() string { panic("private auth error must not be formatted") }
func (e *cyclicAuthLookupError) Unwrap() error {
	if e.visits.Add(1) > 4096 {
		return nil
	}
	return e
}

func TestCyclicGuardLookupCompletesFailureAndReleasesRequestAuthority(t *testing.T) {
	cycle := new(cyclicAuthLookupError)
	var fail atomic.Bool
	fail.Store(true)
	provider := auth.DefineProvider("cyclic_accounts", (authAccount{}).reference(), func(_ context.Context, id int64) (value.Optional[authAccount], error) {
		if fail.Load() {
			return value.Optional[authAccount]{}, cycle
		}
		return value.Set(authAccount{ID: id, Enabled: true}), nil
	}, func(context.Context, authAccount) (bool, error) { return true, nil })
	strategy := auth.DefineStrategy("bearer", func(context.Context, secret.String) (value.Optional[auth.Proof[authAccount, int64]], error) {
		proof, err := auth.NewProof(authAccount{ID: 1}.reference(), auth.Authenticated)
		return value.Set(proof), err
	})
	guard := auth.DefineGuard("cyclic_api", provider, strategy)
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration())
	if err != nil {
		t.Fatal(err)
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	var owned context.Context
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(ctx context.Context, _ authAccount, _ authInput) (anvilhttp.NoContent, error) {
		owned = ctx
		calls.Add(1)
		return anvilhttp.NoContent{}, nil
	}))
	response := authServe(router, []string{"Bearer valid"})
	if response.Code != 500 || calls.Load() != 0 || cycle.visits.Load() == 0 || cycle.visits.Load() > 256 {
		t.Fatal("cyclic lookup did not terminate before entering handler")
	}
	fail.Store(false)
	response = authServe(router, []string{"Bearer valid"})
	if response.Code != 204 || calls.Load() != 1 {
		t.Fatal("lookup failure prevented the next request")
	}
	if _, err := guard.Require(context.WithoutCancel(owned)); err == nil {
		t.Fatal("request authority survived completion")
	}
}
