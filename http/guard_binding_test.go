package http_test

import (
	"context"
	"errors"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"io"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestApplicationRequiresCookieProtectionRegardlessOfPath(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "cookie", &loads)
	source := anvilhttp.CookieCredential("cookie", anvilhttp.DefineCookie("session", anvilhttp.SecretCookie(), anvilhttp.DefaultCookieOptions()))
	endpoint := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "api.cookie", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/api/change")), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	// Secure by default: a cookie source without origin protection needs an
	// explicit, documented opt-out instead of silently accepting cross-site POSTs.
	if _, err := anvilhttp.NewAuthentication(registry, source); !errors.Is(err, fault.Invalid) {
		t.Fatal("unprotected cookie authentication was accepted", err)
	}
	for _, protected := range []bool{false, true} {
		var transport *anvilhttp.Authentication
		var err error
		if protected {
			transport, err = anvilhttp.NewCookieAuthentication(registry, anvilhttp.CSRFConfig{}, source)
		} else {
			transport, err = anvilhttp.NewAuthentication(registry, source.WithoutOriginProtection())
		}
		if err != nil {
			t.Fatal(err)
		}
		group, err := anvilhttp.BindGuard(transport, guard)
		if err != nil {
			t.Fatal(err)
		}
		registration := anvilhttp.Authenticated(endpoint, group, anvilhttp.AllOf(anvilhttp.Scopes(alternativeScopes(t, "profile.write")))).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		})
		settings := application.DefaultSettings()
		app, err := application.New(settings, application.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))).HTTP(func(application.Services) ([]anvilhttp.RouteRegistration, error) {
			return []anvilhttp.RouteRegistration{registration}, nil
		}).Build(t.Context())
		if !protected {
			if err == nil {
				t.Fatal("unprotected cookie route entered ordinary application")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		_ = app.Shutdown(t.Context())
		router := newAuthRouter(t, registration)
		for _, origin := range []string{"", "https://evil.test", "http://example.com"} {
			r := httptest.NewRequest("POST", "http://example.com/api/change", nil)
			r.AddCookie(&stdhttp.Cookie{Name: "session", Value: "valid"})
			if origin != "" {
				r.Header.Set("Origin", origin)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			want := 403
			if origin == "http://example.com" {
				want = 204
			}
			if w.Code != want {
				t.Fatal(origin, w.Code, w.Body.String())
			}
		}
		// Same-name, different declarations do not substitute for registry membership.
		otherRegistry, other, _ := authSetup(t, "cookie", &loads)
		_ = otherRegistry
		if _, err := group.Select(other); err == nil {
			t.Fatal("unregistered alternate guard accepted")
		}
	}
	if _, err := anvilhttp.NewCookieAuthentication(registry, anvilhttp.CSRFConfig{}, anvilhttp.BearerCredential(auth.CredentialName("cookie"))); err == nil {
		t.Fatal("bearer source entered browser policy")
	}
}
