package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type Browser = anvilhttp.BrowserSessions[models.User, model.ID[models.User]]
type VerifiedLogin func(context.Context) (auth.Proof[models.User, model.ID[models.User]], error)

// BrowserLogin keeps credential publication inside Anvil. The proof is supplied
// by a trusted authentication flow; this fixture does not implement passwords.
func BrowserLogin(ctx context.Context, web *Browser, proof auth.Proof[models.User, model.ID[models.User]]) (UserSession, error) {
	return web.Login(ctx, proof, session.IssueOptions{})
}
func BrowserRotate(ctx context.Context, web *Browser) (UserSession, error) { return web.Rotate(ctx) }
func BrowserLogout(ctx context.Context, web *Browser) error                { return web.Logout(ctx) }

// BrowserRoutes uses ordinary DTO-preserving endpoints. Public login/logout
// install browser middleware; guarded routes receive it through Authentication.
func BrowserRoutes(web *Browser, verify VerifiedLogin) (*anvilhttp.Router, error) {
	binding, err := anvilhttp.BindGuard(web.Authentication(), web.Guard())
	if err != nil {
		return nil, err
	}
	endpoint := func(id anvilhttp.RouteID, method anvilhttp.Method, path string, access anvilhttp.Access) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent] {
		idRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: access}, anvilhttp.StaticPath(path))

		return anvilhttp.DefineEndpoint(idRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	}

	loginEndpoint := endpoint("browser.login", anvilhttp.POST, "/login", anvilhttp.Public)

	login := anvilhttp.ConfigureEndpoint(loginEndpoint, anvilhttp.Use(web.Middleware())).Handle(func(ctx context.Context, _ ProfileInput) (anvilhttp.NoContent, error) {
		proof, err := verify(ctx)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		_, err = BrowserLogin(ctx, web, proof)
		return anvilhttp.NoContent{}, err
	})

	profileEndpoint := endpoint("browser.profile", anvilhttp.GET, "/profile", anvilhttp.Guarded)

	profile := anvilhttp.Authenticated(profileEndpoint, binding, binding.AnyActor()).Handle(func(ctx context.Context, user models.User, _ ProfileInput) (anvilhttp.NoContent, error) {
		// Domain code receives the concrete model, and can use its typed getters.
		_, err := web.Guard().Require(ctx)
		return anvilhttp.NoContent{}, err
	})

	rotateEndpoint := endpoint("browser.rotate", anvilhttp.POST, "/rotate", anvilhttp.Guarded)

	rotate := anvilhttp.Authenticated(rotateEndpoint, binding, binding.AnyActor()).Handle(func(ctx context.Context, _ models.User, _ ProfileInput) (anvilhttp.NoContent, error) {
		_, err := BrowserRotate(ctx, web)
		return anvilhttp.NoContent{}, err
	})

	logoutEndpoint := endpoint("browser.logout", anvilhttp.POST, "/logout", anvilhttp.Public)

	logout := anvilhttp.ConfigureEndpoint(logoutEndpoint, anvilhttp.Use(web.Middleware())).Handle(func(ctx context.Context, _ ProfileInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, BrowserLogout(ctx, web)
	})

	return anvilhttp.NewRouter(login, profile, rotate, logout)
}
