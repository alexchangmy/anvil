package http_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/alexchangmy/anvil/attribution"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestHTTPPermissionsRunBeforeDecodingWithVerifiedAttribution(t *testing.T) {
	var loads atomic.Int32
	_, guard, policy := authSetup(t, "bearer", &loads)
	enabled := true
	firstCalls, secondCalls, handlerCalls := 0, 0, 0
	view := auth.DefinePermission("accounts.view", func(ctx context.Context, a authAccount) (bool, error) {
		firstCalls++
		if origin := attribution.FromContext(ctx); origin.Guard() != "api" {
			t.Error("permission evaluated without authenticated origin")
		}
		return enabled && a.ID == 1, nil
	})
	feature := auth.DefinePermission("features.profile", func(context.Context, authAccount) (bool, error) { secondCalls++; return true, nil })
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration(), policy.Registration(), view.Registration(), feature.Registration())
	if err != nil {
		t.Fatal(err)
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	permissions := []auth.Permission[authAccount]{view, feature}
	binding := authBinding(t, transport, guard)
	endpoint := anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions(permissions...)))
	permissions[0] = auth.Permission[authAccount]{}
	registration := endpoint.Handle(func(ctx context.Context, a authAccount, _ authInput) (anvilhttp.NoContent, error) {
		handlerCalls++
		return anvilhttp.NoContent{}, policy.Authorize(ctx, guard, a.ID)
	})
	router := newAuthRouter(t, registration)
	info, err := anvilhttp.InspectAuthenticated(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	want := []auth.PermissionName{"accounts.view", "features.profile"}
	if !slices.Equal(info.Route.Authentication.RequiredPermissions, want) {
		t.Fatal("missing declared permissions")
	}
	info.Route.Authentication.RequiredPermissions[0] = "changed"
	router.Routes()[0].Authentication.RequiredPermissions[0] = "changed"
	if !slices.Equal(router.Routes()[0].Authentication.RequiredPermissions, want) {
		t.Fatal("mutable route permission metadata")
	}
	if response := authServe(router, []string{"Bearer valid"}); response.Code != 204 {
		t.Fatal(response.Code, response.Body.String())
	}
	enabled = false
	// The unknown query would be 400 after decoding. A current permission denial
	// must win first and must not call later permission callbacks or the handler.
	request := httptest.NewRequest("GET", "/profile?undeclared=value", nil)
	request.Header.Set("Authorization", "Bearer valid")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 403 {
		t.Fatal("decoding ran before permission denial", response.Code, response.Body.String())
	}
	if firstCalls != 2 || secondCalls != 1 || handlerCalls != 1 || loads.Load() != 2 {
		t.Fatal("permission or hydration order", firstCalls, secondCalls, handlerCalls, loads.Load())
	}
	enabled = true
	if response := authServe(router, []string{"Bearer valid"}); response.Code != 204 {
		t.Fatal("new grant not observed", response.Code)
	}
	if response := authServe(router, []string{"Bearer pending"}); response.Code == 204 {
		t.Fatal("pending credentials met permissions")
	}
	// A domain permission cannot grant missing token scopes. Scope admission
	// precedes permission callbacks for both unscoped and differently scoped
	// credentials, even when the model would otherwise pass.
	required, err := auth.NewAccessScopes(auth.DefineAccessScope[authAccount]("profile.read"))
	if err != nil {
		t.Fatal(err)
	}
	restricted := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Scopes(required), anvilhttp.Permissions(view, feature))).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		t.Error("unscoped or differently scoped credential reached handler")
		return anvilhttp.NoContent{}, nil
	}))
	before := firstCalls
	for _, token := range []string{"Bearer unscoped", "Bearer valid"} {
		if response := authServe(restricted, []string{token}); response.Code != 403 {
			t.Fatalf("permission expanded %s credential: %d", token, response.Code)
		}
	}
	if firstCalls != before {
		t.Fatal("permission ran before token ceiling")
	}
	for _, candidate := range []anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, authAccount, anvilhttp.NoContent]{anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions(view), anvilhttp.Permissions(view))), anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions[authAccount]())), anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions(view, view))), anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions(auth.DefinePermission("not.registered", func(context.Context, authAccount) (bool, error) { return true, nil }))))} {
		if err := anvilhttp.ValidateAuthenticated(candidate); err == nil {
			t.Fatal("invalid permission requirements accepted")
		}
	}
	if err := anvilhttp.ValidateAuthenticated(anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Permissions(view), anvilhttp.Permissions(view)))); !errors.Is(err, fault.Duplicate) {
		t.Fatal("repeated declaration lost error", err)
	}
}
