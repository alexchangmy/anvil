package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/auth/token"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
	"github.com/alexchangmy/anvil/value"
)

func strictCredentialRequest(handler http.Handler, path, refresh, encoding string) *httptest.ResponseRecorder {
	request := browserRequest(path, refresh, "")
	request.Header.Set("Accept-Encoding", encoding)
	return serveBrowser(handler, request)
}

func TestStrictRefreshCookieTransport(t *testing.T) {
	first, now := tokenWireIssue(t, token.Renewable)
	rotated, _ := tokenWireIssue(t, token.Renewable)
	cookie := refreshCookie(t)
	scope := anvilhttp.Within(anvilhttp.CredentialTestScope(t))
	refresh := anvilhttp.DefineEndpoint(refreshRoute("strict.refresh", "/refresh"), anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookie(cookie), anvilhttp.TokenCookieResponse[authAccount, int64](cookie, 200, now), scope)
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	guarded := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "strict.guarded", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/guarded")), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.ClearRefreshCookie(cookie, anvilhttp.EmptyResponse(204)), scope)
	binding := authBinding(t, transport, guard)
	router, err := anvilhttp.NewRouter(
		refresh.Handle(func(context.Context, refreshCookieInput) (tokenWireIssued, error) { return rotated, nil }),
		anvilhttp.Authenticated(guarded, binding, binding.AnyActorSigningOut()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
			t.Error("unverified request reached the clearing endpoint")
			return anvilhttp.NoContent{}, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := anvilhttp.ApplyMiddleware(router, anvilhttp.Compression(anvilhttp.DefaultCompressionConfig()))
	if err != nil {
		t.Fatal(err)
	}
	original, _ := first.RefreshSecret().Get()
	next, _ := rotated.RefreshSecret().Get()
	success := strictCredentialRequest(handler, "/refresh", original.Reveal(), "identity")
	delivered := success.Result().Cookies()
	if success.Code != 200 || len(delivered) != 1 || delivered[0].Name != refreshCookieName || delivered[0].Value != next.Reveal() {
		t.Fatal("eligible success lost the rotated cookie")
	}
	for _, test := range []struct {
		path, cookie string
		status       int
		clear        bool
	}{
		{"/refresh", original.Reveal(), 406, false},
		{"/refresh", "", 401, true},
		{"/guarded", original.Reveal(), 401, false},
	} {
		response := strictCredentialRequest(handler, test.path, test.cookie, "gzip, identity;q=0")
		if response.Code != test.status || response.Body.String() != `{"code":"bad_request"}` || response.Header().Get("Content-Encoding") != "" {
			t.Fatalf("%s: unexpected strict response (status %d, body bytes %d)", test.path, response.Code, response.Body.Len())
		}
		if test.clear && !cleared(response) || !test.clear && len(response.Result().Cookies()) != 0 {
			t.Fatalf("%s: unexpected Set-Cookie on %d", test.path, test.status)
		}
		if (response.Header().Get("WWW-Authenticate") == "Bearer") != (test.path == "/guarded") {
			t.Fatalf("%s: challenge for wrong source", test.path)
		}
	}
}

func TestStrictBrowserSessionCredentialFollowsRepresentation(t *testing.T) {
	_, browser := memoryBrowserSessions(t)
	proof := browserProof(t)
	// A body-bearing POST lets representation negotiation reject a successful
	// issuance. A bodyless 204 would be ineligible for that negotiation.
	response := anvilhttp.CredentialTestResponse(t)
	login := anvilhttp.DefineEndpoint(refreshRoute("strict.login", "/login"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), response, anvilhttp.Within(anvilhttp.CredentialTestScope(t)), anvilhttp.Use(browser.Middleware()))
	router := newAuthRouter(t, login.Handle(func(ctx context.Context, _ authInput) (anvilhttp.ServiceResult, error) {
		_, err := browser.Login(ctx, proof, session.IssueOptions{})
		return anvilhttp.ServiceResult{}, err
	}))
	handler, err := anvilhttp.ApplyMiddleware(router, anvilhttp.Compression(anvilhttp.DefaultCompressionConfig()))
	if err != nil {
		t.Fatal(err)
	}
	for _, coding := range []string{"identity", "gzip, identity;q=0", "identity"} {
		response := strictCredentialRequest(handler, "/login", "", coding)
		if coding == "identity" {
			cookies := response.Result().Cookies()
			if response.Code != 200 || len(cookies) != 1 || cookies[0].Name != string(anvilhttp.DefaultBrowserSessionConfig().Cookie) || cookies[0].Value == "" || strings.Contains(response.Body.String(), cookies[0].Value) {
				t.Fatal("eligible login did not deliver its private session cookie")
			}
		} else if response.Code != 406 || response.Body.String() != `{"code":"bad_request"}` || len(response.Result().Cookies()) != 0 {
			t.Fatal("rejected representation published the login credential", response.Code)
		}
	}
}

func TestStrictActorMiddlewareAndOpaqueRejection(t *testing.T) {
	backend, browser := memoryBrowserSessions(t)
	binding := authBinding(t, browser.Authentication(), browser.Guard())
	scope := anvilhttp.Within(anvilhttp.CredentialTestScope(t))
	guarded := func(path string, m anvilhttp.Middleware) anvilhttp.RouteRegistration {
		endpoint := anvilhttp.ConfigureEndpoint(browserEndpoint(path, anvilhttp.POST, anvilhttp.Guarded), scope)
		return anvilhttp.Authenticated(endpoint, binding, binding.AnyActor(), anvilhttp.ActorMiddleware[authAccount](m)).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		})
	}
	var constructed bool
	opaque := anvilhttp.DefineMiddleware(anvilhttp.PasswordConfirmationMiddlewareID, func(next http.Handler) (http.Handler, error) { constructed = true; return next, nil }).PreservesIdempotentResponses()
	if _, err := anvilhttp.NewRouter(guarded("/impostor", opaque)); err == nil || !strings.Contains(err.Error(), string(opaque.ID())) || !strings.Contains(err.Error(), "impostor") || constructed {
		t.Fatalf("actor middleware validation: error %v, constructed %t", err, constructed)
	}
	proof := browserProof(t)
	login := anvilhttp.ConfigureEndpoint(browserEndpoint("/login", anvilhttp.POST, anvilhttp.Public), scope, anvilhttp.Use(browser.Middleware()))
	router, err := anvilhttp.NewRouter(login.Handle(func(ctx context.Context, _ authInput) (anvilhttp.NoContent, error) {
		_, err := browser.Login(ctx, proof, session.IssueOptions{})
		return anvilhttp.NoContent{}, err
	}), guarded("/confirm", browser.RequirePasswordConfirmation(time.Hour)), guarded("/self", browser.RefuseImpersonation()))
	if err != nil {
		t.Fatal(err)
	}
	signedIn := browserServe(router, "POST", "/login", nil)
	cookie := issuedCookie(t, signedIn)
	check := func(path string, status int) {
		t.Helper()
		w := browserServe(router, "POST", path, cookie)
		body := ""
		if status == 403 {
			body = `{"code":"bad_request"}`
		}
		if w.Code != status || w.Body.String() != body || w.Result().Header.Get("WWW-Authenticate") != "" {
			t.Fatalf("%s: status %d", path, w.Code)
		}
	}
	check("/self", 204)
	check("/confirm", 403)
	identity, err := authAccount{ID: 2}.reference().Identity()
	if err != nil {
		t.Fatal(err)
	}
	id, err := model.NewIDAt[session.Record](backend.now)
	if err != nil {
		t.Fatal(err)
	}
	actorHash, err := session.ParseDigest(strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	backend.record.Impersonator = value.Set(session.Impersonator{Subject: identity, Guard: browser.Guard().Name(), Session: id})
	backend.record.ImpersonatorHash = actorHash
	check("/self", 403)
	backend.record.Impersonator = value.Optional[session.Impersonator]{}
	backend.record.ImpersonatorHash = session.Digest{}
	check("/self", 204)
}

func TestStrictBearerFailuresUseFinalSourceChallenge(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	adapter, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, adapter, guard)
	protected := anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Guarded), anvilhttp.Within(anvilhttp.CredentialTestScope(t)))
	router := newAuthRouter(t, anvilhttp.Authenticated(protected, binding, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	for _, tc := range []struct {
		method    string
		token     string
		status    int
		challenge string
	}{
		{"GET", "missing", 401, "Bearer"},
		{"HEAD", "missing", 401, "Bearer"},
		{"GET", "pending", 403, ""},
		{"GET", "valid", 204, ""},
	} {
		request := httptest.NewRequest(tc.method, "/profile", nil)
		request.Header.Set("Authorization", "Bearer "+tc.token)
		w := serveBrowser(router, request)
		body := ""
		if tc.status >= 400 && tc.method != "HEAD" {
			body = `{"code":"bad_request"}`
		}
		if w.Code != tc.status || w.Body.String() != body || w.Result().Header.Get("WWW-Authenticate") != tc.challenge {
			t.Fatalf("%s guard %s: status %d with challenge %q", tc.method, tc.token, w.Code, w.Result().Header.Get("WWW-Authenticate"))
		}
	}
}

func TestStrictTicketHeadRetainsPrivacyAndDoesNotRedeem(t *testing.T) {
	binding, redeemer := ticketEndpointSetup(t)
	normal := redeemer.redeem
	redeemed := 0
	redeemer.redeem = func(ctx context.Context, s secret.String) (value.Optional[auth.BoundCredential], error) {
		redeemed++
		return normal(ctx, s)
	}
	endpoint := anvilhttp.ConfigureEndpoint(authEndpoint(anvilhttp.Guarded), anvilhttp.Within(anvilhttp.CredentialTestScope(t)))
	router := newAuthRouter(t, anvilhttp.TicketAuthenticated(endpoint, binding, redeemer, binding.AnyActor()).Handle(func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	for _, tc := range []struct {
		method        string
		status, count int
	}{{"HEAD", 405, 0}, {"GET", 204, 1}} {
		w := serveBrowser(router, httptest.NewRequest(tc.method, "/profile?ticket=example", nil))
		header := w.Result().Header
		if w.Code != tc.status || w.Body.Len() != 0 || redeemed != tc.count || header.Get("Referrer-Policy") != "no-referrer" || header.Get("Cache-Control") != "no-store" || header.Get("WWW-Authenticate") != "" {
			t.Fatalf("ticket %s: status %d, redemptions %d", tc.method, w.Code, redeemed)
		}
		if tc.method == "HEAD" && (header.Get("Allow") != "GET" || header.Get("Content-Type") != "application/json") {
			t.Fatal("ticket HEAD lost the protected 405 headers")
		}
	}
}

func TestStrictBrowserSessionNestedDispatch(t *testing.T) {
	scope := anvilhttp.Within(anvilhttp.CredentialTestScope(t))
	t.Run("strict_parent", func(t *testing.T) { checkBrowserSessionNestedDispatch(t, scope) })
	t.Run("ordinary_parent_with_strict_sibling", func(t *testing.T) {
		sibling := anvilhttp.ConfigureEndpoint(browserEndpoint("/sibling", anvilhttp.GET, anvilhttp.Public), scope).Handle(func(context.Context, authInput) (anvilhttp.NoContent, error) { return anvilhttp.NoContent{}, nil })
		checkBrowserSessionNestedDispatch(t, nil, sibling)
	})
}
