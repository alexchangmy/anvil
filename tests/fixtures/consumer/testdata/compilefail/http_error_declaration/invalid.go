package invalid

import (
	"errors"

	"anvil.test/consumer/httpendpoints"
	http "github.com/alexchangmy/anvil/http"
)

var _ = http.ConfigureEndpoint(httpendpoints.Reserve, http.Errors(errors.New("unsafe public text")))
