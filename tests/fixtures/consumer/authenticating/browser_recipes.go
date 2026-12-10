package authenticating

import (
	"context"
	"time"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

// doc-example:begin browser-session-type
type UserBrowserSessions = anvilhttp.BrowserSessions[models.User, model.ID[models.User]]

// doc-example:end browser-session-type

func browserSessionTransport(sessions *session.Sessions[models.User, model.ID[models.User]]) (*UserBrowserSessions, error) {
	// doc-example:begin browser-session-transport
	registry, err := auth.NewRegistry(auth.DefaultConfig(), sessions.Guard().Registration())
	if err != nil {
		return nil, err
	}
	return anvilhttp.NewBrowserSessions(registry, sessions, anvilhttp.DefaultBrowserSessionConfig())
	// doc-example:end browser-session-transport
}

func rememberBrowserLogin(ctx context.Context, web *UserBrowserSessions, verifiedProof auth.Proof[models.User, model.ID[models.User]]) (session.Info[models.User, model.ID[models.User]], error) {
	// doc-example:begin remember-browser-login
	info, err := web.Login(ctx, verifiedProof, session.IssueOptions{Remember: true})
	if err != nil {
		return session.Info[models.User, model.ID[models.User]]{}, err
	}
	// Build the response DTO from allowed presentation values.
	// doc-example:end remember-browser-login
	return info, nil
}

// doc-example:begin rotate-and-logout-browser
func rotateBrowser(ctx context.Context, web *UserBrowserSessions) (session.Info[models.User, model.ID[models.User]], error) {
	return web.Rotate(ctx)
}

func logoutBrowser(ctx context.Context, web *UserBrowserSessions) error {
	return web.Logout(ctx)
}

// doc-example:end rotate-and-logout-browser

func confirmPasswordRoute(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], browser *UserBrowserSessions) (anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent], error) {
	// doc-example:begin confirm-password-route
	binding, err := anvilhttp.BindGuard(browser.Authentication(), browser.Guard())
	if err != nil {
		return anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]{}, err
	}
	route := anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)),
		anvilhttp.ActorMiddleware[models.User](browser.RequirePasswordConfirmation(15*time.Minute)))
	// doc-example:end confirm-password-route
	return route, nil
}

func browserLoginRoute(web *UserBrowserSessions, verify func(context.Context) (auth.Proof[models.User, model.ID[models.User]], error)) anvilhttp.RouteRegistration {
	// doc-example:begin typed-browser-login
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "browser.login", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/login"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	registration := anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Use(web.Middleware())).Handle(func(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		proof, err := verify(ctx)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		_, err = web.Login(ctx, proof, session.IssueOptions{Remember: true})
		return anvilhttp.NoContent{}, err
	})
	// doc-example:end typed-browser-login
	return registration
}
