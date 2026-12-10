package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

var wrong = h.Download{}.WithMediaType(h.EntityTag("\"revision\""))
