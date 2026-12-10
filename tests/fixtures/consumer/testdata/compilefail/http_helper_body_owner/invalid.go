package invalid

import (
	"anvil.test/consumer/httpdto"
	"github.com/alexchangmy/anvil/http"
)

var _ http.Body[httpdto.OrderResponse] = httpdto.UpdateUserBody()
