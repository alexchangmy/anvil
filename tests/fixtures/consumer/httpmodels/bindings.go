// Package httpmodels verifies automatic route-model resolution in a consumer.
package httpmodels

import (
	"context"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type UserPath = httpkernel.UserPath
type UserResponse = httpdto.UserResponse

// doc-example:begin http-model-binding-show-request
type ShowRequest = modelbinding.Input[UserPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User]

// doc-example:end http-model-binding-show-request

var Show = anvilhttp.DefineEndpoint(
	httpkernel.ShowUser,
	anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), httpdto.UserResponseResponse(200),
)

type ShowEndpoint = anvilhttp.Endpoint[UserPath, anvilhttp.NoQuery, anvilhttp.NoBody, UserResponse]

type ShowHandler = func(context.Context, ShowRequest) (UserResponse, error)

// doc-example:begin http-model-binding-user-by-id
func UserByID(db database.Executor) modelbinding.Resolver[UserPath, models.User] {
	return modelbinding.ByKey(db, orm.Keyed(models.Users.Query().Where(orm.Eq(models.Users.Status, models.StatusActive)), models.Users.Key()),
		func(p UserPath) model.ID[models.User] { return p.User })
}

func Router(db database.Executor, show ShowEndpoint, handle ShowHandler) (*anvilhttp.Router, error) {
	showUserBinding := anvilhttp.ForBinding(show)

	showUserEndpoint := UserByID(db)
	bound := modelbinding.Bind(showUserBinding, showUserEndpoint)

	return anvilhttp.NewRouter(bound.Handle(handle))
}

// doc-example:end http-model-binding-user-by-id

type Presenter struct{}

func (Presenter) Show(_ context.Context, in ShowRequest) (httpdto.UserResponse, error) {
	return httpdto.UserResponse{ID: in.Model.ID, Email: in.Model.Email, State: in.Model.Status}, nil
}

// Natural keys retain their declared type through the same typed Find API.
type CountryPath struct{ Country models.CountryCode }

func CountryByCode(db database.Executor) modelbinding.Resolver[CountryPath, models.Country] {
	return modelbinding.ByKey(db, orm.Keyed(models.Countries.Query(), models.Countries.Key()), func(p CountryPath) models.CountryCode { return p.Country })
}

// doc-example:begin http-model-binding-order-within-user
// A child resolver supplies its domain ownership scope through ordinary typed
// predicates. An existing child outside the supplied parent resolves as absent.
type OrderPath struct {
	User  model.ID[models.User]
	Order model.ID[models.Order]
}

func OrderWithinUser(db database.Executor) modelbinding.Resolver[OrderPath, models.Order] {
	return modelbinding.Define(func(ctx context.Context, p OrderPath) (value.Optional[models.Order], error) {
		return orm.Keyed(models.Orders.Query().Where(orm.Eq(models.Orders.BuyerID, p.User)), models.Orders.Key()).Find(ctx, db, p.Order)
	})
}

// doc-example:end http-model-binding-order-within-user
