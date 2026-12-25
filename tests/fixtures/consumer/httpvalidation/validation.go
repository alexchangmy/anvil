// Package httpvalidation exercises typed validation on existing generated DTOs.
package httpvalidation

import (
	dto "anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	routes "anvil.test/consumer/httpkernel"
	filters "anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

// doc-example:begin update-endpoint-type
type UpdateEndpoint = anvilhttp.Endpoint[routes.UserPath, filters.NearbyInput, dto.UpdateUser, dto.UserResponse]

// doc-example:end update-endpoint-type

// doc-example:begin validate-http-body
func validatedUpdate(endpoint UpdateEndpoint) UpdateEndpoint {
	return anvilhttp.ValidateBody(endpoint,
		validation.Rules(validation.WithLabel(dto.UpdateUserValidationFields().Email, "Email address"), validation.Optional(validation.NonBlank[string]())),
		validation.Rules(validation.WithLabel(dto.UpdateUserValidationFields().Nickname, "Display name"), validation.Optional(validation.Nullable(validation.MinLength[string](2)))),
	)
}

// doc-example:end validate-http-body

// Update applies the application field labels to its declared endpoint.
var Update = validatedUpdate(httpendpoints.Update)

func Router(service httpendpoints.Service) (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(Update.Handle(handleUpdate(service)))
}
