package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"context"
)

var _ = httpendpoints.Update.Handle(func(context.Context, httpendpoints.UpdateRequest) (httpdto.OrderResponse, error) {
	return httpdto.OrderResponse{}, nil
})
