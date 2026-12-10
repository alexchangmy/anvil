package authenticating

import (
	"context"
	stdhttp "net/http"

	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/ratelimit"
)

func signedBoundOrder(endpoint anvilhttp.Endpoint[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], binding anvilhttp.GuardBinding[models.User], signer anvilhttp.URLSigner, orders modelbinding.Resolver[OrderPath, models.Order]) anvilhttp.RouteRegistration {
	// doc-example:begin signed-bound-order
	secured := anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)))
	signed := anvilhttp.SignedAuthenticated(secured, signer)
	transport := anvilhttp.ForSignedAuthenticatedBinding(signed)
	bound := modelbinding.BindAuthenticated(transport, orders)
	registration := bound.Handle(func(ctx context.Context, user models.User,
		in modelbinding.Input[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.Order],
	) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, ReadOrder.Authorize(ctx, binding.Guard(), in.Model)
	})
	// doc-example:end signed-bound-order
	return registration
}

func authenticatedRawRoute(route anvilhttp.Route[OrderPath], binding anvilhttp.GuardBinding[models.User], handle func(stdhttp.ResponseWriter, *stdhttp.Request, models.User, OrderPath)) anvilhttp.RouteRegistration {
	// doc-example:begin authenticated-raw-route
	secured := anvilhttp.RouteAuthenticated(route, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)))
	registration := anvilhttp.HandleAuthenticatedRaw(secured, func(w stdhttp.ResponseWriter,
		r *stdhttp.Request, user models.User, path OrderPath,
	) {
		handle(w, r, user, path)
	})
	// doc-example:end authenticated-raw-route
	return registration
}

func actorMiddlewareOrder(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], binding anvilhttp.GuardBinding[models.User], store *ratelimit.Store, tenantOf func(context.Context, models.User) (TenantID, error)) (ProfileEndpoint, error) {
	// doc-example:begin actor-middleware-order
	tenant := anvilhttp.DefineMiddleware("app.tenant", func(next stdhttp.Handler) (stdhttp.Handler, error) {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			user, err := binding.Guard().Require(r.Context())
			if err != nil {
				anvilhttp.WriteError(w, r, err)
				return
			}
			tenantID, err := tenantOf(r.Context(), user)
			if err != nil {
				anvilhttp.WriteError(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithTenant(r.Context(), tenantID)))
		}), nil
	})
	limiter, err := ratelimit.Define("api.users", anvilhttp.ActorKeys(), ratelimit.PerMinute(120)).Bind(store)
	if err != nil {
		return ProfileEndpoint{}, err
	}
	secured := anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)),
		anvilhttp.ActorMiddleware[models.User](anvilhttp.RateLimitByActor(limiter, binding.Guard()), tenant))
	// doc-example:end actor-middleware-order
	return secured, nil
}

// doc-example:begin tenant-request-metadata
// TenantID identifies the tenant selected by application authorization.
type TenantID string

type tenantContextKey struct{}

// WithTenant attaches the selected tenant to this request.
func WithTenant(ctx context.Context, tenant TenantID) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, tenant)
}

// doc-example:end tenant-request-metadata
