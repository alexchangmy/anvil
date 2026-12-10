package invalid

import (
	"anvil.test/consumer/httpdto"
	"context"
	"github.com/alexchangmy/anvil/contract"
)

func Encode() {
	_, _ = contract.Slice(httpdto.UserResponseJSON()).Encode(context.Background(), []httpdto.OrderResponse{}, contract.JSONLimits{})
}
