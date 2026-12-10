package openapi_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/openapi"
)

type cookieUser struct{ ID int64 }

func TestOpenAPIDescribesTheRefreshCookieWithoutASecret(t *testing.T) {
	cookie := anvilhttp.DefineRefreshCookie("__Host-refresh-user", anvilhttp.CSRFConfig{})
	route := func(id anvilhttp.RouteID, path string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}
	refresh := anvilhttp.DefineEndpoint(route("web.refresh", "/refresh"), anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookie(cookie), anvilhttp.TokenCookieResponse[cookieUser, int64](cookie, 200, clock.System{}))
	logout := anvilhttp.DefineEndpoint(route("web.logout", "/logout"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.ClearRefreshCookie(cookie, anvilhttp.EmptyResponse(204)))
	cookieLogout := anvilhttp.DefineEndpoint(route("web.cookie_logout", "/session/logout"), anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookieLogout(cookie), anvilhttp.ClearRefreshCookie(cookie, anvilhttp.EmptyResponse(204)))
	router, err := anvilhttp.NewRouter(
		refresh.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshTokenRequest]) (token.Issued[cookieUser, int64], error) {
			t.Fatal("export invoked handler")
			return token.Issued[cookieUser, int64]{}, nil
		}),
		logout.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		cookieLogout.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshCookieLogoutRequest]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := source.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range snapshot.HTTP {
		if operation.RefreshCookie == nil || operation.RefreshCookie.Name != cookie.Name() {
			t.Fatal("manifest lost the refresh cookie", operation.Name)
		}
	}
	data, err := openapi.Render(source, openapi.Options{Title: "Portal", APIVersion: "1"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "refresh_token") {
		t.Fatal("OpenAPI exposes a refresh token field")
	}
	var document struct {
		Paths map[string]map[string]struct {
			RequestBody json.RawMessage              `json:"requestBody"`
			Security    []map[string][]string        `json:"security"`
			Responses   map[string]map[string]any    `json:"responses"`
			Cookie      *anvilhttp.RefreshCookieInfo `json:"x-anvil-refresh-cookie"`
		} `json:"paths"`
		Components struct {
			SecuritySchemes map[string]map[string]string `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	post := document.Paths["/refresh"]["post"]
	if post.RequestBody != nil || len(post.Security) != 1 || post.Cookie == nil || !post.Cookie.Reads || !post.Cookie.Sets {
		t.Fatal("refresh operation shape", string(data))
	}
	for name := range post.Security[0] {
		scheme := document.Components.SecuritySchemes[name]
		if scheme["type"] != "apiKey" || scheme["in"] != "cookie" || scheme["name"] != "__Host-refresh-user" {
			t.Fatal("refresh cookie security scheme", scheme)
		}
	}
	// A cookie logout reads the cookie when present and also succeeds without it.
	cookieLogoutOperation := document.Paths["/session/logout"]["post"]
	if cookieLogoutOperation.RequestBody != nil || cookieLogoutOperation.Cookie == nil || !cookieLogoutOperation.Cookie.Optional || !cookieLogoutOperation.Cookie.Clears || len(cookieLogoutOperation.Security) != 2 || len(cookieLogoutOperation.Security[0]) != 1 || len(cookieLogoutOperation.Security[1]) != 0 {
		t.Fatal("cookie logout operation shape", cookieLogoutOperation.Security)
	}
	for path, status := range map[string]string{"/refresh": "200", "/logout": "204", "/session/logout": "204"} {
		if _, ok := document.Paths[path]["post"].Responses[status]["headers"]; !ok {
			t.Fatal("success response does not document Set-Cookie", path)
		}
	}
	if _, ok := post.Responses["401"]["headers"]; !ok {
		t.Fatal("401 does not document the clearing Set-Cookie")
	}
}
