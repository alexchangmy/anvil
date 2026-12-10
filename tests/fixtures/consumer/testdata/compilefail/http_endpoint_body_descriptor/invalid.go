package invalid

import (
	"anvil.test/consumer/httpdto"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ anvilhttp.Body[httpdto.UpdateUser] = anvilhttp.JSONBody(httpdto.OrderResponseJSON())
