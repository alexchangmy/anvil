package httpvalidation

import (
	"context"

	dto "anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
)

// AsyncRouter uses the same request lifecycle and 422 mapping as local rules.
// The lookup may be a scoped database query or an application API adapter.
func AsyncRouter(service httpendpoints.Service, lookup validation.Lookup[string]) (*anvilhttp.Router, error) {
	endpoint := asyncValidatedUpdate(httpendpoints.Update, lookup)
	return anvilhttp.NewRouter(endpoint.Handle(service.Update))
}

// doc-example:begin validation-expanded-async-router
func asyncValidatedUpdate(endpoint UpdateEndpoint, lookup validation.Lookup[string]) UpdateEndpoint {
	fields := dto.UpdateUserValidationFields()
	return anvilhttp.ValidateBody(endpoint, validation.Parallel(
		validation.Rules(validation.WithLabel(fields.Email, "Email address"), validation.Optional(validation.Bail(validation.Email[string](), validation.Unique(lookup)))),
		validation.Rules(fields.Nickname, validation.Optional(validation.Nullable(validation.Lowercase[string]()))),
	))
}

// doc-example:end validation-expanded-async-router

// OwnEmailRouter is declared once. The trusted route key of the user being
// updated is provided per request through a validation slot, so the lookup
// can exclude that user's own address while the rule selects the body field.
func OwnEmailRouter(service httpendpoints.Service, current validation.Slot[model.ID[models.User]], emails validation.Lookup[string]) (*anvilhttp.Router, error) {
	body := validation.DefineField("body", func(input httpendpoints.UpdateRequest) dto.UpdateUser { return input.Body })
	fields := dto.UpdateUserValidationFields()
	endpoint := anvilhttp.ValidateInput(httpendpoints.Update, validation.Provide(current,
		func(_ context.Context, input httpendpoints.UpdateRequest) (model.ID[models.User], error) {
			return input.Path.User, nil
		},
		validation.Rules(body, validation.Rules(fields.Email, validation.Optional(validation.Requires(current, validation.Unique(emails))))),
	))
	return anvilhttp.NewRouter(endpoint.Handle(service.Update))
}
