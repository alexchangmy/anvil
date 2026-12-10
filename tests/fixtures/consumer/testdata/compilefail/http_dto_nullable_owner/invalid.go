package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/value"
)

var _ = contract.JSON[value.Nullable[httpdto.OrderResponse]](contract.Nullable(httpdto.UserResponseJSON()))
