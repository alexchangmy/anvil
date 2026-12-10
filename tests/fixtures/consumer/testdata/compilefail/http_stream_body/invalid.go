package invalid

import (
	h "github.com/alexchangmy/anvil/http"
	"strings"
)

var bad = h.StreamContent{Body: strings.NewReader("missing Close")}
