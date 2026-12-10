package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

var disposition string = "attachment"
var bad = h.Stream{}.WithDisposition(disposition)
