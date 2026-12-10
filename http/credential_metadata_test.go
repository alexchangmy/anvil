package http_test

import (
	"sync/atomic"
	"testing"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestBoundCredentialMetadataUsesActualHTTPSource(t *testing.T) {
	for _, kind := range []anvilhttp.CredentialKind{anvilhttp.BearerCredentialKind, anvilhttp.CookieCredentialKind} {
		var loads atomic.Int32
		registry, guard, _ := authSetup(t, "credential", &loads)
		source := anvilhttp.BearerCredential("credential")
		want := "Authorization"
		if kind == anvilhttp.CookieCredentialKind {
			want = "app_session"
			source = anvilhttp.CookieCredential("credential", anvilhttp.DefineCookie(anvilhttp.CookieName(want), anvilhttp.SecretCookie(), anvilhttp.DefaultCookieOptions())).WithoutOriginProtection()
		}
		transport, err := anvilhttp.NewAuthentication(registry, source)
		if err != nil {
			t.Fatal(err)
		}
		route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "credential.inspect", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/"))
		binding := authBinding(t, transport, guard)
		info, err := anvilhttp.InspectAuthenticatedRoute(anvilhttp.RouteAuthenticated(route, binding, binding.AnyActor()))
		if err != nil {
			t.Fatal(err)
		}
		if info.Authentication.Credential.Kind != kind || info.Authentication.Credential.Name != want || info.Authentication.Credential.Source != "credential" || info.Authentication.Credential.Validate() != nil || loads.Load() != 0 {
			t.Fatal("credential metadata differs from bound source")
		}
	}
}
