package invalid

import (
	"anvil.test/consumer/httpdto"
	"context"
	"github.com/alexchangmy/anvil/contract"
)

func Decode() (httpdto.OrderResponse, error) {
	return httpdto.UserResponseJSON().Decode(context.Background(), nil, contract.JSONLimits{})
}
