package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/contract"
)

var _ = contract.JSON[httpdto.OrderResponse](httpdto.UserResponseJSON())
