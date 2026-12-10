package authenticating

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/oauth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/httpclient"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
)

func socialProviders(googleID string, googleSecret secret.String, githubID string, githubSecret secret.String) (oauth.Provider, oauth.Provider) {
	// doc-example:begin social-providers
	google := oauth.Google(oauth.Credentials{
		ClientID:     googleID,
		ClientSecret: googleSecret, // Loaded through the application's secret configuration.
		RedirectURL:  "https://app.example/auth/google/callback",
	})
	github := oauth.GitHub(oauth.Credentials{
		ClientID:     githubID,
		ClientSecret: githubSecret,
		RedirectURL:  "https://app.example/auth/github/callback",
	})
	// doc-example:end social-providers
	return google, github
}

func socialClient(ctx context.Context, google oauth.Provider) (*oauth.Client, *httpclient.Client, error) {
	// doc-example:begin social-client
	policy, err := google.Destinations()
	if err != nil {
		return nil, nil, err
	}
	config := httpclient.DefaultConfig("oauth.google")
	config.Destination = policy
	outbound, err := httpclient.New(config, nil)
	if err != nil {
		return nil, nil, err
	}
	client, err := oauth.NewClient(google, outbound, clock.System{})
	if err != nil {
		return nil, nil, errors.Join(err, outbound.Close(ctx))
	}
	// The application owns outbound and closes it during shutdown.
	// doc-example:end social-client
	return client, outbound, nil
}

func socialLoginRoutes(services application.Services, client *oauth.Client, web *anvilhttp.BrowserSessions[models.User, model.ID[models.User]], handoffs SocialHandoffs) (*anvilhttp.Router, error) {
	// doc-example:begin social-flow-routes
	encrypter, err := services.CookieEncrypter()
	if err != nil {
		return nil, err
	}
	flow, err := oauth.NewFlow(client, encrypter, "__Host-anvil_oauth_google")
	if err != nil {
		return nil, err
	}
	cookie := anvilhttp.DefineCookie("__Host-social-handoff", anvilhttp.SecretCookie(), anvilhttp.DefaultCookieOptions())

	startRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "auth.google", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/auth/google"))
	start := anvilhttp.HandleRaw(startRoute, func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
		location, err := flow.Start(r.Context(), w)
		if err != nil {
			anvilhttp.WriteError(w, r, err)
			return
		}
		stdhttp.Redirect(w, r, location, stdhttp.StatusFound)
	})
	callbackRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "auth.google.callback", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/auth/google/callback"))
	callback := anvilhttp.HandleRaw(callbackRoute, func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
		profile, err := flow.Finish(w, r)
		if err != nil {
			anvilhttp.WriteError(w, r, err)
			return
		}
		handoff, err := handoffs.Stage(r.Context(), profile)
		if err != nil {
			anvilhttp.WriteError(w, r, err)
			return
		}
		if err := cookie.Set(r.Context(), w, handoff); err != nil {
			anvilhttp.WriteError(w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		io.WriteString(w, `<form method="post" action="/auth/google/complete"><button>Continue signing in</button></form>`)
	})
	capture := anvilhttp.DefineMiddleware("auth.google.handoff", func(next stdhttp.Handler) (stdhttp.Handler, error) {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			supplied, err := cookie.Read(r)
			if err != nil {
				anvilhttp.WriteError(w, r, err)
				return
			}
			handoff, present := supplied.Get()
			if !present {
				anvilhttp.WriteError(w, r, auth.Unauthenticated)
				return
			}
			if err := cookie.Clear(w); err != nil {
				anvilhttp.WriteError(w, r, err)
				return
			}
			ctx := context.WithValue(r.Context(), socialHandoffContextKey{}, handoff)
			next.ServeHTTP(w, r.WithContext(ctx))
		}), nil
	})
	completeRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "auth.google.complete", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/auth/google/complete"))
	endpoint := anvilhttp.DefineEndpoint(completeRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	complete := anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Use(web.Middleware(), capture)).Handle(func(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		handoff, ok := ctx.Value(socialHandoffContextKey{}).(secret.String)
		if !ok {
			return anvilhttp.NoContent{}, auth.Unauthenticated
		}
		proof, err := handoffs.Consume(ctx, handoff)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		_, err = web.Login(ctx, proof, session.IssueOptions{})
		return anvilhttp.NoContent{}, err
	})
	return anvilhttp.NewRouter(start, callback, complete)
	// doc-example:end social-flow-routes
}

// doc-example:begin social-handoff-state
// SocialHandoffs is application-owned, bounded, expiring, single-use login state.
// Stage returns an unguessable token and stores only the verified identity needed
// for login. Consume atomically removes it, resolves the current local account
// and returns its proof with the application's required assurance.
type SocialHandoffs interface {
	Stage(context.Context, oauth.Profile) (secret.String, error)
	Consume(context.Context, secret.String) (auth.Proof[models.User, model.ID[models.User]], error)
}

type socialHandoffContextKey struct{}

// doc-example:end social-handoff-state
