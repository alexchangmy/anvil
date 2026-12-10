package httpendpoints

import (
	"context"
	"strings"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin compose-endpoint
type UpdateService interface {
	UpdateValues(context.Context, model.ID[models.User], UpdateUser) (UserResponse, error)
}

func GuideRouter(service UpdateService) (*anvilhttp.Router, error) {
	api := anvilhttp.DefineScope("/api", "api")
	users := anvilhttp.DefineScope("/members", "members").Within(api)

	route := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{ID: "update", Method: anvilhttp.PATCH, Access: anvilhttp.Public},
		UserPathDescriptor(),
	)
	route = anvilhttp.ConfigureRoute(route, anvilhttp.Within(users))

	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(),
		UpdateUserBody(), UserResponseResponse(200))
	endpoint = anvilhttp.ValidateBody(endpoint,
		validation.Rules(UpdateUserValidationFields().Email, validation.Optional(validation.NonBlank[string]())))
	endpoint = anvilhttp.PrepareEndpoint(endpoint, func(_ context.Context, in anvilhttp.Input[UserPath, anvilhttp.NoQuery, UpdateUser]) (anvilhttp.NoQuery, UpdateUser, error) {
		if email, present := in.Body.Email.Get(); present {
			in.Body.Email = value.Set(strings.TrimSpace(email))
		}
		return in.Query, in.Body, nil
	})
	return anvilhttp.NewRouter(endpoint.Handle(func(ctx context.Context, in anvilhttp.Input[UserPath, anvilhttp.NoQuery, UpdateUser]) (UserResponse, error) {
		return service.UpdateValues(ctx, in.Path.User, in.Body)
	}))
}

// doc-example:end compose-endpoint

var (
	UserPathDescriptor         = httpkernel.UserPathDescriptor
	UpdateUserBody             = httpdto.UpdateUserBody
	UserResponseResponse       = httpdto.UserResponseResponse
	UpdateUserValidationFields = httpdto.UpdateUserValidationFields
)
