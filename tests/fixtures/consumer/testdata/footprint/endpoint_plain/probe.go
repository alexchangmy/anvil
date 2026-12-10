package endpoint_plain

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func Route() anvilhttp.RouteRegistration {
	route := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{
			ID:     "probe.ping",
			Method: anvilhttp.POST,
			Access: anvilhttp.Public,
		},
		anvilhttp.StaticPath("/ping"),
	)
	endpoint := anvilhttp.DefineEndpoint(
		route,
		anvilhttp.EmptyQuery(),
		anvilhttp.EmptyBody(),
		anvilhttp.EmptyResponse(204),
	)
	return endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	})
}
