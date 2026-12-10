package invalid

import (
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

var bad = h.StreamContent{Length: value.Set("10")}
