package authenticating

import (
	"context"
	stdhttp "net/http"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
)

// doc-example:begin order-path
// OrderPath carries the application order key parsed from the route.
type OrderPath struct{ Order model.ID[models.Order] }

// doc-example:end order-path

// doc-example:begin bound-order-aliases
type OrderInput = modelbinding.Input[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.Order]
type OrderEndpoint = anvilhttp.AuthenticatedEndpoint[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]
type OrderTransport = modelbinding.AuthenticatedTransport[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]

// doc-example:end bound-order-aliases

type SignedOrderEndpoint = anvilhttp.SignedAuthenticatedEndpoint[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.User, anvilhttp.NoContent]

var showOrder = func() anvilhttp.Endpoint[OrderPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent] {
	ordersShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "orders.show", Method: anvilhttp.GET, Access: anvilhttp.Guarded},
		anvilhttp.DefinePath("/orders/{order}", anvilhttp.Param("order", anvilhttp.ModelIDPath[models.Order](), func(p *OrderPath) *model.ID[models.Order] { return &p.Order })))
	return anvilhttp.DefineEndpoint(
		ordersShowRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204),
	)
}()

func Orders(binding anvilhttp.GuardBinding[models.User]) OrderEndpoint {
	guardOrdersShow := anvilhttp.Authenticated(showOrder, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)))

	return guardOrdersShow
}
func SignedOrders(endpoint OrderEndpoint, signer anvilhttp.URLSigner) SignedOrderEndpoint {
	return anvilhttp.SignedAuthenticated(endpoint, signer)
}
func OrderResource(db database.Executor) modelbinding.Resolver[OrderPath, models.Order] {
	return modelbinding.ByKey(db, orm.Keyed(models.Orders.Query(), models.Orders.Key()), func(path OrderPath) model.ID[models.Order] { return path.Order })
}

// BoundOrder composes subject admission and one typed resource lookup, then the
// existing resource policy before domain behavior. A signature does not authorize
// another member's order. The same binding accepts an ordinary or signed endpoint.
// doc-example:begin authenticated-resource
func BoundOrder(endpoint OrderTransport, resolver modelbinding.Resolver[OrderPath, models.Order], guard auth.Guard[models.User], read func(context.Context, models.User, models.Order) error) anvilhttp.RouteRegistration {
	if read == nil {
		return anvilhttp.InvalidRouteRegistration(fault.New(fault.Invalid, "order route requires domain behavior"))
	}
	return modelbinding.BindAuthenticated(endpoint, resolver).Handle(func(ctx context.Context, subject models.User, input OrderInput) (anvilhttp.NoContent, error) {
		if err := ReadOrder.Authorize(ctx, guard, input.Model); err != nil {
			return anvilhttp.NoContent{}, err
		}
		return anvilhttp.NoContent{}, read(ctx, subject, input.Model)
	})
}

// doc-example:end authenticated-resource

var nativeProfile = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "profile.native", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/profile/native"))

func NativeProfile(binding anvilhttp.GuardBinding[models.User]) anvilhttp.AuthenticatedRoute[anvilhttp.NoPath, models.User] {
	profileNativeEndpoint := anvilhttp.RouteAuthenticated(nativeProfile, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)))

	return profileNativeEndpoint
}
func NativeProfileHandler(route anvilhttp.AuthenticatedRoute[anvilhttp.NoPath, models.User], handler func(stdhttp.ResponseWriter, *stdhttp.Request, models.User, anvilhttp.NoPath)) anvilhttp.RouteRegistration {
	return anvilhttp.HandleAuthenticatedRaw(route, handler)
}
