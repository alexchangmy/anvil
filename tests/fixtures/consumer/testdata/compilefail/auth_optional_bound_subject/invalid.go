package invalid

import (
	"anvil.test/consumer/models"
	"context"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/value"
)

var endpoint modelbinding.AuthenticatedEndpoint[h.NoPath, h.NoQuery, h.NoBody, value.Optional[models.User], models.Order, h.NoContent]
var _ = endpoint.Handle(func(context.Context, models.User, modelbinding.Input[h.NoPath, h.NoQuery, h.NoBody, models.Order]) (h.NoContent, error) {
	return h.NoContent{}, nil
})
