package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

var media string = "text/plain"
var bad = h.StreamResponse(media)
