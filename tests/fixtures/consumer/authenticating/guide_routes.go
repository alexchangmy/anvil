package authenticating

import (
	"context"
	"time"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin bind-token-guard
func TokenBinding(tokens *UserTokens) (anvilhttp.GuardBinding[models.User], error) {
	guard := tokens.Guard()
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration(), ViewAccount.Registration(), ReadOrder.Registration())
	if err != nil {
		return anvilhttp.GuardBinding[models.User]{}, err
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential(guard.Source()))
	if err != nil {
		return anvilhttp.GuardBinding[models.User]{}, err
	}
	return anvilhttp.BindGuard(transport, guard)
}

// doc-example:end bind-token-guard

// doc-example:begin configure-bound-scopes
func securedProfile(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], binding anvilhttp.GuardBinding[models.User], scopes auth.AccessScopes[models.User], viewAccount auth.Permission[models.User]) ProfileEndpoint {
	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes), anvilhttp.Permissions(viewAccount)))
}

// doc-example:end configure-bound-scopes

// doc-example:begin open-profile
func openProfile(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], binding anvilhttp.GuardBinding[models.User]) ProfileEndpoint {
	return anvilhttp.Authenticated(endpoint, binding, binding.AnyActor())
}

// doc-example:end open-profile

// doc-example:begin scoped-resource-policy
func ScopedOrderRoute(db database.Executor, endpoint OrderEndpoint, binding anvilhttp.GuardBinding[models.User], read func(context.Context, models.User, models.Order) error) anvilhttp.RouteRegistration {
	guard := binding.Guard()
	resolver := modelbinding.Define(func(ctx context.Context, path OrderPath) (value.Optional[models.Order], error) {
		actor, err := guard.Require(ctx)
		if err != nil {
			return value.Optional[models.Order]{}, err
		}
		return orm.Keyed(models.Orders.Query().Where(orm.Eq(models.Orders.BuyerID, actor.ID)), models.Orders.Key()).Find(ctx, db, path.Order)
	})

	endpointBinding := anvilhttp.ForAuthenticatedBinding(endpoint)
	bound := modelbinding.BindAuthenticated(endpointBinding, resolver)

	authorized := modelbinding.AuthorizeAuthenticatedResource(bound, func(ctx context.Context, _ models.User, in OrderInput) error {
		return ReadOrder.Authorize(ctx, guard, in.Model)
	})
	return authorized.Handle(func(ctx context.Context, actor models.User, in OrderInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, read(ctx, actor, in.Model)
	})
}

// doc-example:end scoped-resource-policy

// doc-example:begin token-lifetime
func ShortLivedTokens(store *token.Store, provider auth.Provider[models.User, model.ID[models.User]], scopes auth.AccessScopes[models.User]) (*UserTokens, error) {
	return token.New(store, "users.short", provider, "users.short.bearer", scopes,
		token.WithLifetimes(token.Lifetimes{Renewable: token.Lifetime{
			Access: 5 * time.Minute, RefreshIdle: 12 * time.Hour, Absolute: 24 * time.Hour,
		}}))
}

// doc-example:end token-lifetime

// doc-example:begin token-ticket
func TicketRoute(tokens *UserTokens, binding anvilhttp.GuardBinding[models.User]) (anvilhttp.RouteRegistration, error) {
	scopes, err := auth.NewAccessScopes(auth.DefineAccessScope[models.User]("realtime.connect"))
	if err != nil {
		return anvilhttp.RouteRegistration{}, err
	}
	realtimeTicketRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "realtime.ticket", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/realtime/ticket"))
	endpoint := anvilhttp.DefineEndpoint(
		realtimeTicketRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.TicketResponse[models.User, model.ID[models.User]](200, clock.System{}),
	)

	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes))).Handle(func(ctx context.Context, _ models.User, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (token.Ticket[models.User, model.ID[models.User]], error) {
		return tokens.IssueTicket(ctx)
	}), nil
}

// doc-example:end token-ticket

// doc-example:begin refresh-cookie
var UserRefreshCookie = anvilhttp.DefineRefreshCookie("__Host-refresh-user", anvilhttp.CSRFConfig{})

// doc-example:end refresh-cookie

// SecuredOrder applies this application's declared scopes and permission to its order route.
func SecuredOrder(binding anvilhttp.GuardBinding[models.User]) (OrderEndpoint, error) {
	scopes, err := OrderReadScopes()
	if err != nil {
		return OrderEndpoint{}, err
	}
	return anvilhttp.Authenticated(showOrder, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes), anvilhttp.Permissions(ViewAccount))), nil
}

// doc-example:begin signing-out
func signingOut(tokens *UserTokens, binding anvilhttp.GuardBinding[models.User]) anvilhttp.RouteRegistration {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "session.logout", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/session/logout"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	return anvilhttp.Authenticated(endpoint, binding, binding.AnyActorSigningOut()).Handle(func(ctx context.Context, _ models.User, _ ProfileInput) (anvilhttp.NoContent, error) {
		_, err := tokens.RevokeCurrent(ctx)
		return anvilhttp.NoContent{}, err
	})
}

// doc-example:end signing-out
