package clientcontracts

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// BrowserLogin proves that the auth descriptor uses the DTO's declared JSON key.
//
//anvil:dto http=body
type BrowserLogin struct {
	Email    string `json:"login_id" client:"kind=email"`
	Password string `json:"password" client:"kind=password"`
}

// browserAuthRoutes registers the real browser cookie adapters and guarded
// profile without requiring a token store. This contract fixture has no issuing
// authority, so login and refresh deny credentials. The authenticating consumer
// exercises issuance and rotation against its PostgreSQL token store.
func browserAuthRoutes(binding anvilhttp.GuardBinding[Account]) []anvilhttp.RouteRegistration {
	cookie := anvilhttp.DefineRefreshCookie("__Host-refresh-client", anvilhttp.CSRFConfig{})
	route := func(id string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: anvilhttp.RouteID("browser." + id), Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/browser/"+id))
	}
	response := anvilhttp.TokenCookieResponse[Account, int64](cookie, 200, clock.System{})

	loginRoute := route("login")
	login := anvilhttp.DefineEndpoint(loginRoute, anvilhttp.EmptyQuery(), BrowserLoginBody(), response)

	refreshRoute := route("refresh")
	refresh := anvilhttp.DefineEndpoint(refreshRoute, anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookie(cookie), response)

	logoutRoute := route("logout")
	logout := anvilhttp.DefineEndpoint(logoutRoute, anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookieLogout(cookie), anvilhttp.ClearRefreshCookie(cookie, anvilhttp.EmptyResponse(204)))

	browserProfileRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "browser.profile", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/browser/profile"))
	profile := anvilhttp.DefineEndpoint(
		browserProfileRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), MemberResponse(200),
	)

	return []anvilhttp.RouteRegistration{
		login.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, BrowserLogin]) (token.Issued[Account, int64], error) {
			return token.Issued[Account, int64]{}, auth.Unauthenticated
		}),
		refresh.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshTokenRequest]) (token.Issued[Account, int64], error) {
			return token.Issued[Account, int64]{}, auth.Unauthenticated
		}),
		logout.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshCookieLogoutRequest]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		anvilhttp.Authenticated(profile, binding, binding.AnyActor()).Handle(func(_ context.Context, actor Account, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (Member, error) {
			return Member{Display: actor.Display}, nil
		}),
	}
}
