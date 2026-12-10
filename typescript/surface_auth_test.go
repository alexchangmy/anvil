package typescript

import (
	"errors"
	"github.com/alexchangmy/anvil/contract"
	"testing"

	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// Manifest decoding also rejects these names. Exercise the emitter's guard
// directly so a future metadata boundary change cannot bypass auth validation.
func TestSurfaceAuthRequiresHostCookie(t *testing.T) {
	surface := Surface{Name: "user", Auth: &SurfaceAuth{Guard: "user", Login: "login", Refresh: "refresh", Logout: "logout", Profile: "profile", Identifier: "email"}}
	document := manifest.Document{HTTP: []manifest.Operation{
		{Route: anvilhttp.RouteInfo{ID: "login"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "refresh-user", Sets: true}},
		{Route: anvilhttp.RouteInfo{ID: "refresh"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "refresh-user", Reads: true, Sets: true}},
		{Route: anvilhttp.RouteInfo{ID: "logout"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "refresh-user", Reads: true, Clears: true}},
		{Route: anvilhttp.RouteInfo{ID: "profile", Authentication: &anvilhttp.AuthenticationInfo{Guard: "user"}}},
	}}
	_, err := renderSurfaceAuth("api", surface, document, document, naming{})
	const want = `surface "user" refresh cookie "refresh-user" requires a __Host- name`
	if !errors.Is(err, fault.Invalid) || err.Error() != "invalid: "+want {
		t.Fatalf("expected invalid with message %q, got %v", want, err)
	}
}

func TestSurfaceAuthRejectsUnsuppliedInputs(t *testing.T) {
	for _, route := range []anvilhttp.RouteID{"login", "refresh", "logout", "profile"} {
		for _, input := range []string{"path", "query", "headers", "body", "idempotency", "signedURL"} {
			if route == "login" && input == "body" {
				continue
			}
			t.Run(string(route)+"/"+input, func(t *testing.T) {
				surface := Surface{Name: "user", Auth: &SurfaceAuth{Guard: "user", Login: "login", Refresh: "refresh", Logout: "logout", Profile: "profile", Identifier: "email"}}
				document := manifest.Document{HTTP: []manifest.Operation{
					{Route: anvilhttp.RouteInfo{ID: "login"}, Body: &manifest.Payload{Type: "LoginBody"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "__Host-refresh-user", Sets: true}},
					{Route: anvilhttp.RouteInfo{ID: "refresh"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "__Host-refresh-user", Reads: true, Sets: true}},
					{Route: anvilhttp.RouteInfo{ID: "logout"}, RefreshCookie: &anvilhttp.RefreshCookieInfo{Name: "__Host-refresh-user", Reads: true, Clears: true}},
					{Route: anvilhttp.RouteInfo{ID: "profile", Authentication: &anvilhttp.AuthenticationInfo{Guard: "user"}}},
				}, Types: []contract.Type{{ID: "LoginBody", Kind: contract.ObjectKind, Properties: []contract.Property{{Name: "email"}, {Name: "password"}}}}}
				for i := range document.HTTP {
					op := &document.HTTP[i]
					if op.Route.ID != route {
						continue
					}
					switch input {
					case "path":
						op.Path = []manifest.Parameter{{Name: "tenant", Required: true}}
					case "query":
						op.Query = []manifest.Parameter{{Name: "tenant", Required: true}}
					case "headers":
						op.Headers = []manifest.Parameter{{Name: "X-Tenant", Required: true}}
					case "body":
						op.Body = &manifest.Payload{Type: "LoginBody"}
					case "idempotency":
						op.Idempotency = &anvilhttp.IdempotencyInfo{}
					case "signedURL":
						op.Route.SignedURL = &anvilhttp.SignedURLInfo{}
					}
				}
				_, err := renderSurfaceAuth("api", surface, document, document, naming{})
				if !errors.Is(err, fault.Invalid) {
					t.Fatalf("unsupplied %s on %s accepted: %v", input, route, err)
				}
			})
		}
	}
}
