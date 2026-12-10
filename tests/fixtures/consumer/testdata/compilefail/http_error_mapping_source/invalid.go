package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

var _ = h.MapFailures(h.BadRequest)
