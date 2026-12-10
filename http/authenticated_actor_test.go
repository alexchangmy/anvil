package http_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/ratelimit"
	"github.com/alexchangmy/anvil/ratelimit/memory"
	"github.com/alexchangmy/anvil/value"
)

func actorLimiter(t *testing.T, name ratelimit.Name, limit ratelimit.Limit) ratelimit.Limiter[anvilhttp.ActorKey] {
	t.Helper()
	local, err := memory.New(100, clock.System{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { local.Close() })
	store, err := ratelimit.NewStore(local, ratelimit.DefaultConfig(keyspace.Namespace{Application: "http", Environment: "actor"}))
	if err != nil {
		t.Fatal(err)
	}
	limiter, err := ratelimit.Define(name, anvilhttp.ActorKeys(), limit).Bind(store)
	if err != nil {
		t.Fatal(err)
	}
	return limiter
}

// Actor-stage middleware runs after authentication and reads the concrete
// model from the request scope without another provider lookup; ordinary
// route middleware still runs before authentication.
func TestActorMiddlewareRunsAfterAuthenticationWithConcreteModel(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	before := anvilhttp.DefineMiddleware("app.before", func(next http.Handler) (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := guard.Require(r.Context()); err == nil {
				t.Error("pre-authentication middleware saw an actor")
			}
			order = append(order, "before")
			next.ServeHTTP(w, r)
		}), nil
	})
	tenant := anvilhttp.DefineMiddleware("app.tenant", func(next http.Handler) (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, err := guard.Require(r.Context())
			if err != nil || actor.ID != 1 {
				t.Error("actor stage lacks the authenticated model", err)
			}
			order = append(order, "tenant")
			next.ServeHTTP(w, r)
		}), nil
	})
	binding := authBinding(t, transport, guard)
	route := anvilhttp.Authenticated(anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Guarded), anvilhttp.Use(before)), binding, binding.AnyActor(), anvilhttp.ActorMiddleware[authAccount](tenant)).Handle(func(_ context.Context, actor authAccount, _ authInput) (anvilhttp.NoContent, error) {
		order = append(order, "handler")
		return anvilhttp.NoContent{}, nil
	})
	router := newAuthRouter(t, route)
	if w := authServe(router, []string{"Bearer valid"}); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(order) != 3 || order[0] != "before" || order[1] != "tenant" || order[2] != "handler" || loads.Load() != 1 {
		t.Fatal("unexpected middleware order or model lookups", order, loads.Load())
	}
	order = nil
	if w := authServe(router, nil); w.Code != 401 || len(order) != 1 {
		t.Fatal("actor stage ran without authentication", w.Code, order)
	}
	if registration := anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor(), anvilhttp.ActorMiddleware[authAccount]()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}); func() error { _, err := anvilhttp.NewRouter(registration); return err }() == nil {
		t.Fatal("empty actor middleware declaration accepted")
	}
}

// Actor quotas are per authenticated model and fall back to the client network
// for anonymous requests; installed before authentication, the request fails
// instead of silently limiting by IP.
func TestRateLimitByActorKeysAuthenticatedModels(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	limiter := actorLimiter(t, "actors", ratelimit.PerMinute(1))
	handler := func(context.Context, value.Optional[authAccount], authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}
	binding := authBinding(t, transport, guard)
	router := newAuthRouter(t, anvilhttp.OptionallyAuthenticated(authEndpoint(anvilhttp.Public), binding, anvilhttp.ActorMiddleware[authAccount](anvilhttp.RateLimitByActor(limiter, guard))).Handle(handler))
	for _, step := range []struct {
		header string
		status int
	}{{"Bearer valid", 204}, {"Bearer valid", 429}, {"Bearer other", 204}, {"", 204}, {"", 429}} {
		var headers []string
		if step.header != "" {
			headers = []string{step.header}
		}
		if w := authServe(router, headers); w.Code != step.status {
			t.Fatal(step.header, w.Code, w.Body.String())
		}
	}
	misplaced := actorLimiter(t, "misplaced", ratelimit.PerMinute(10))
	router = newAuthRouter(t, anvilhttp.OptionallyAuthenticated(anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Public), anvilhttp.Use(anvilhttp.RateLimitByActor(misplaced, guard))), binding).Handle(handler))
	if w := authServe(router, []string{"Bearer valid"}); w.Code < 500 {
		t.Fatal("pre-authentication actor limit fell back to another key", w.Code)
	}
}

// Sensitive browser routes require a recent password confirmation on the
// current session; the confirmation window uses the session store's clock.
func TestBrowserRouteRequiresRecentPasswordConfirmation(t *testing.T) {
	s := browserPrepare(t)
	proof := browserProof(t)
	login := anvilhttp.ConfigureEndpoint(browserEndpoint("/login", anvilhttp.POST, anvilhttp.Public), anvilhttp.Use(s.web.Middleware())).Handle(func(ctx context.Context, _ authInput) (anvilhttp.NoContent, error) {
		_, err := s.web.Login(ctx, proof, session.IssueOptions{})
		return anvilhttp.NoContent{}, err
	})
	binding := authBinding(t, s.web.Authentication(), s.web.Guard())
	confirm := anvilhttp.Authenticated(browserEndpoint("/confirm", anvilhttp.POST, anvilhttp.Guarded), binding, binding.AnyActor()).Handle(func(ctx context.Context, _ authAccount, _ authInput) (anvilhttp.NoContent, error) {
		// A real route re-verifies the password with auth.PasswordLogin.Confirm first.
		_, err := s.sessions.ConfirmCurrent(ctx)
		return anvilhttp.NoContent{}, err
	})
	sensitive := anvilhttp.Authenticated(browserEndpoint("/sensitive", anvilhttp.POST, anvilhttp.Guarded), binding, binding.AnyActor(), anvilhttp.ActorMiddleware[authAccount](s.web.RequirePasswordConfirmation(15*time.Minute))).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	})
	router, err := anvilhttp.NewRouter(login, confirm, sensitive)
	if err != nil {
		t.Fatal(err)
	}
	cookie := issuedCookie(t, browserServe(router, "POST", "/login", nil))
	if w := browserServe(router, "POST", "/sensitive", cookie); w.Code != 403 {
		t.Fatal("unconfirmed session reached a sensitive route", w.Code)
	}
	if w := browserServe(router, "POST", "/confirm", cookie); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := browserServe(router, "POST", "/sensitive", cookie); w.Code != 204 {
		t.Fatal("confirmed session rejected", w.Code, w.Body.String())
	}
	s.clock.Advance(16 * time.Minute)
	if w := browserServe(router, "POST", "/sensitive", cookie); w.Code != 403 {
		t.Fatal("stale confirmation accepted", w.Code)
	}
	if w := browserServe(router, "POST", "/sensitive", nil); w.Code != 401 {
		t.Fatal("anonymous request reached confirmation", w.Code)
	}
}
