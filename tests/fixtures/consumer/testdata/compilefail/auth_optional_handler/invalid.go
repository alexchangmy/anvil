package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func bad(endpoint authenticating.OptionalProfileEndpoint) {
	_ = endpoint.Handle(func(context.Context, models.User, authenticating.ProfileInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	})
}
