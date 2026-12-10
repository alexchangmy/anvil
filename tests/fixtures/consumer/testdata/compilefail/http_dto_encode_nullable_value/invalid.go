package invalid

import (
	"anvil.test/consumer/httpdto"
	"context"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/value"
)

func Encode() {
	_, _ = contract.Nullable(httpdto.UserResponseJSON()).Encode(context.Background(), value.Of(httpdto.OrderResponse{}), contract.JSONLimits{})
}
