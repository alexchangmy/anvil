package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpsigned"
	"context"
)

var links httpsigned.Links
var _ = links.Preview.Handle(func(context.Context, httpendpoints.UpdateRequest) (httpdto.UserResponse, error) {
	return httpdto.UserResponse{}, nil
})
