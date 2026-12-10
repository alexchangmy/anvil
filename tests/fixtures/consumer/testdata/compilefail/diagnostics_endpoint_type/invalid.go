package compilefail

import (
	"github.com/alexchangmy/anvil/diagnostics"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/observability"
)

var route h.AuthenticatedRoute[h.NoPath, int]
var _ = diagnostics.Route(nil, route, observability.HTTP)
