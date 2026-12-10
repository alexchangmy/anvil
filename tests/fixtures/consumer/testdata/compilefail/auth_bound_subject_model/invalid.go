package invalid

import (
	"anvil.test/consumer/models"
	"context"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var endpoint modelbinding.AuthenticatedEndpoint[h.NoPath, h.NoQuery, h.NoBody, models.User, models.Order, h.NoContent]
var _ = endpoint.Handle(func(context.Context, models.Order, modelbinding.Input[h.NoPath, h.NoQuery, h.NoBody, models.Order]) (h.NoContent, error) {
	return h.NoContent{}, nil
})
