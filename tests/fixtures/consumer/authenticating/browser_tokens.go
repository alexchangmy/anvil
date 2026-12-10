package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

// RefreshLogoutInput carries the refresh cookie, when the browser presented one.
type RefreshLogoutInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshCookieLogoutRequest]

// BrowserTokenRoutes serves the same token guard to a browser SPA: the access
// token stays a bearer credential in JSON, while the refresh token travels only
// in the HttpOnly refresh cookie. name prefixes the route IDs and paths so two
// guards, each with its own cookie, can share one origin.
func BrowserTokenRoutes(tokens *UserTokens, clock clock.Clock, verify VerifiedLogin, cookie anvilhttp.RefreshCookie, name string, scopes auth.AccessScopes[models.User]) (*anvilhttp.Router, error) {
	login, refresh := browserTokenDelivery(tokens, clock, verify, cookie, name, scopes)
	logout := browserTokenLogout(tokens, cookie, name)
	return anvilhttp.NewRouter(login, refresh, logout)
}

// doc-example:begin browser-token-delivery
func browserTokenDelivery(tokens *UserTokens, clock clock.Clock, verify func(context.Context) (auth.Proof[models.User, model.ID[models.User]], error), cookie anvilhttp.RefreshCookie, name string, scopes auth.AccessScopes[models.User]) (anvilhttp.RouteRegistration, anvilhttp.RouteRegistration) {
	route := func(id string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: anvilhttp.RouteID(name + "." + id), Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/"+name+"/"+id))
	}
	response := anvilhttp.TokenCookieResponse[models.User, model.ID[models.User]](cookie, 200, clock)

	loginRoute := route("login")

	login := anvilhttp.DefineEndpoint(loginRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), response).Handle(func(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (IssuedUserToken, error) {
		proof, err := verify(ctx)
		if err != nil {
			return IssuedUserToken{}, err
		}
		return StartVerifiedToken(ctx, tokens, proof, "Browser", true, scopes)
	})
	// The handler is the same as for the JSON refresh body.
	refreshRoute := route("refresh")

	refresh := anvilhttp.DefineEndpoint(refreshRoute, anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookie(cookie), response).Handle(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshTokenRequest]) (IssuedUserToken, error) {
		return RefreshFromBody(ctx, tokens, input.Body)
	})

	return login, refresh
}

// doc-example:end browser-token-delivery

// doc-example:begin browser-token-logout
func browserTokenLogout(tokens *UserTokens, cookie anvilhttp.RefreshCookie, name string) anvilhttp.RouteRegistration {
	logoutRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: anvilhttp.RouteID(name + ".logout"), Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/"+name+"/logout"))

	logout := anvilhttp.DefineEndpoint(logoutRoute, anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenCookieLogout(cookie),
		anvilhttp.ClearRefreshCookie(cookie, anvilhttp.EmptyResponse(204))).Handle(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshCookieLogoutRequest]) (anvilhttp.NoContent, error) {
		if refresh, ok := input.Body.RefreshToken.Get(); ok {
			if _, err := tokens.LogoutRefresh(ctx, refresh.Secret()); err != nil {
				return anvilhttp.NoContent{}, err
			}
		}
		return anvilhttp.NoContent{}, nil
	})

	return logout
}

// doc-example:end browser-token-logout
