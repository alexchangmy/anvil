// Package httpendpoints verifies typed transport composition in a consumer.
package httpendpoints

import (
	"context"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// UpdateRequest retains generated declarations from all three input sources.
type UpdateRequest = anvilhttp.Input[httpkernel.UserPath, httpquery.NearbyInput, httpdto.UpdateUser]

var Update = func() anvilhttp.Endpoint[httpkernel.UserPath, httpquery.NearbyInput, httpdto.UpdateUser, httpdto.UserResponse] {
	usersUpdateRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "users.update", Method: anvilhttp.PATCH, Access: anvilhttp.Public}, httpkernel.UserPathDescriptor())
	return anvilhttp.DefineEndpoint(
		usersUpdateRoute,
		httpquery.NearbyInputDescriptor(),
		httpdto.UpdateUserBody(),
		httpdto.UserResponseResponse(200),
	)
}()

// Service is a domain boundary: transport parsing stays inside Anvil.
type Service interface {
	Update(context.Context, UpdateRequest) (httpdto.UserResponse, error)
}

func Router(service Service) (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(Update.Handle(service.Update))
}
