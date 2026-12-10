package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ = httpendpoints.Update.Handle(func(context.Context, anvilhttp.Input[httpkernel.UserPath, httpquery.NearbyInput, httpdto.OrderResponse]) (httpdto.UserResponse, error) {
	return httpdto.UserResponse{}, nil
})
