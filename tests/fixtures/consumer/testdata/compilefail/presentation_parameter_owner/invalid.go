package invalid

import (
	"anvil.test/consumer/clientcontracts"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ anvilhttp.QueryParameter[clientcontracts.Payload] = clientcontracts.SearchPresentation()
