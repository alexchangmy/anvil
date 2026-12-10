package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpquery"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ = httpendpoints.Update.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, httpquery.NearbyInput, httpdto.UpdateUser]) (httpdto.UserResponse, error) {
	return httpdto.UserResponse{}, nil
})
