package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/http"
)

var _ http.Response[httpdto.OrderResponse] = httpdto.UserResponseResponse(200)
