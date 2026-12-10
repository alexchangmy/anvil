package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	h "github.com/alexchangmy/anvil/http"
)

var endpoint authenticating.SignedOrderEndpoint
var _ = endpoint.Handle(func(context.Context, models.Order, h.Input[authenticating.OrderPath, h.NoQuery, h.NoBody]) (h.NoContent, error) {
	return h.NoContent{}, nil
})
