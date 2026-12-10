// Package httpmiddleware composes native middleware with generated endpoints.
package httpmiddleware

import (
	"context"
	stdhttp "net/http"
	"net/netip"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/ratelimit"
)

type UpdateEndpoint = anvilhttp.Endpoint[httpkernel.UserPath, httpquery.NearbyInput, httpdto.UpdateUser, httpdto.UserResponse]

type UpdateHandler = func(context.Context, httpendpoints.UpdateRequest) (httpdto.UserResponse, error)

// doc-example:begin middleware-scope
const RouteTrace anvilhttp.MiddlewareID = "app.route-trace"

var trace = anvilhttp.DefineMiddleware(RouteTrace, func(next stdhttp.Handler) (stdhttp.Handler, error) {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if matched, ok := anvilhttp.MatchedRoute(r.Context()); ok {
			w.Header().Set("X-Matched-Route", string(matched.ID))
		}
		next.ServeHTTP(w, r)
	}), nil
})

var API = anvilhttp.DefineScope("/api", "api").WithMiddleware(trace)

func Router(update UpdateEndpoint, handle UpdateHandler) (*anvilhttp.Router, error) {
	scoped := anvilhttp.ConfigureEndpoint(update, anvilhttp.Within(API))
	return anvilhttp.NewRouter(scoped.Handle(handle))
}

// doc-example:end middleware-scope

var Update = anvilhttp.ConfigureEndpoint(httpendpoints.Update, anvilhttp.Within(API))

// doc-example:begin middleware-route
func Probe(policy anvilhttp.Middleware) anvilhttp.RouteRegistration {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{
		ID: "probe", Method: anvilhttp.GET, Access: anvilhttp.Public,
	}, anvilhttp.StaticPath("/probe"))
	route = anvilhttp.ConfigureRoute(route, anvilhttp.Use(policy))

	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	return endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	})
}

// doc-example:end middleware-route

// doc-example:begin middleware-global
func GlobalApplication(ctx context.Context, settings application.Settings, policies ...anvilhttp.Middleware) (*application.App, error) {
	return application.New(settings).Use(policies...).Build(ctx)
}

// doc-example:end middleware-global

// doc-example:begin middleware-credential-group
func CredentialGroup(parent anvilhttp.Scope, limiter ratelimit.Limiter[netip.Addr]) anvilhttp.Scope {
	return anvilhttp.DefineScope("/credentials", "credentials").Within(parent).
		WithMiddleware(anvilhttp.RateLimitByIP(limiter))
}

// doc-example:end middleware-credential-group
