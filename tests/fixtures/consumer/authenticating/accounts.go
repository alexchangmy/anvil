// Package authenticating verifies model-first framework usage, not a login app.
package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type UserProvider = auth.Provider[models.User, model.ID[models.User]]
type UserStrategy = auth.Strategy[models.User, model.ID[models.User]]
type ProfileInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]

// doc-example:begin profile-endpoint-type
type ProfileEndpoint = anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]

// doc-example:end profile-endpoint-type

type ProfileDeclaration = anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent]
type OptionalProfileEndpoint = anvilhttp.OptionalAuthenticationEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]

// Users reuses the declared stored primary-key codec and ordinary typed query.
// No Actor hydration, key string conversion or custom persistence schema exists.
func Users(executor database.Executor) UserProvider {
	return auth.DefineProvider("users", orm.IdentityOf(models.Users.Table, models.Users.Key()).ReferenceOf((models.User{})), func(ctx context.Context, id model.ID[models.User]) (value.Optional[models.User], error) {
		return orm.Find(ctx, executor, models.Users.Table, id)
	}, func(_ context.Context, user models.User) (bool, error) {
		return user.Status == models.StatusActive, nil
	})
}

// doc-example:begin resource-policy
var ReadOrder = auth.DefinePolicy("orders.read", func(_ context.Context, user models.User, order models.Order) (bool, error) {
	return order.BuyerID == user.ID, nil
})

// doc-example:end resource-policy

// AccountGuards shows two independently verified strategies sharing one model
// provider. Built-in session persistence is demonstrated in sessions.go; these
// arguments are verified strategy adapters, not a request-level credential bypass.
// doc-example:begin register-guards
func AccountGuards(provider auth.Provider[models.User, model.ID[models.User]], token auth.Strategy[models.User, model.ID[models.User]], session auth.Strategy[models.User, model.ID[models.User]]) (*auth.Registry, auth.Guard[models.User], auth.Guard[models.User], error) {
	api := auth.DefineGuard("users.api", provider, token)
	web := auth.DefineGuard("users.web", provider, session)
	registry, err := auth.NewRegistry(auth.DefaultConfig(), api.Registration(), web.Registration(), ReadOrder.Registration(), ViewAccount.Registration())
	return registry, api, web, err
}

// doc-example:end register-guards

func CurrentUser(ctx context.Context, guard auth.Guard[models.User]) (models.User, error) {
	return guard.Require(ctx)
}

// doc-example:begin check-resource-policy
func CheckOrder(ctx context.Context, guard auth.Guard[models.User], order models.Order) error {
	return ReadOrder.Authorize(ctx, guard, order)
}

// doc-example:end check-resource-policy
func RestoreIdentity(provider UserProvider, identity model.Identity) (model.Reference[models.User, model.ID[models.User]], error) {
	return provider.Parse(identity)
}

func DeclareProfile() ProfileDeclaration {
	profileRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "profile", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/profile"))
	return anvilhttp.DefineEndpoint(profileRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
}

func Profile(binding anvilhttp.GuardBinding[models.User], rule anvilhttp.AccessRule[models.User]) ProfileEndpoint {
	declaration := DeclareProfile()
	return anvilhttp.Authenticated(declaration, binding, rule)
}
func ProfileRoute(endpoint ProfileEndpoint, guard auth.Guard[models.User]) anvilhttp.RouteRegistration {
	return endpoint.Handle(func(ctx context.Context, user models.User, _ ProfileInput) (anvilhttp.NoContent, error) {
		// Business code receives the concrete model. Reusing a guard in a service or
		// policy keeps this request's already resolved user; no second query runs.
		again, err := guard.Require(ctx)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		return anvilhttp.NoContent{}, ReadOrder.Authorize(ctx, guard, models.Order{BuyerID: again.ID, ID: model.ID[models.Order]{}})
	})
}
