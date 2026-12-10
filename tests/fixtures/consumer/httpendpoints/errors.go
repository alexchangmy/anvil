package httpendpoints

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

// SeatUnavailable is the public failure declaration reused by transport and
// domain behavior. Internal causes remain ordinary Go errors.
// doc-example:begin declared-seat-error
var SeatUnavailable = anvilhttp.DefineError("seats.unavailable", 409, "The selected seat is no longer available.")

var Reserve = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent] {
	seatsReserveRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "seats.reserve", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/seats/reserve"))
	seatsReserveEndpoint := anvilhttp.DefineEndpoint(
		seatsReserveRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204),
	)
	return anvilhttp.ConfigureEndpoint(seatsReserveEndpoint, anvilhttp.Errors(SeatUnavailable))
}()

// doc-example:end declared-seat-error

// ReservationService defines only the domain operation.
type ReservationService interface{ Reserve(context.Context) error }

func ReservationRouter(service ReservationService) (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(Reserve.Handle(func(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, service.Reserve(ctx)
	}))
}
