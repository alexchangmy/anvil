package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

var wrong = h.Download{}.WithDisposition(h.MediaType("text/plain"))
