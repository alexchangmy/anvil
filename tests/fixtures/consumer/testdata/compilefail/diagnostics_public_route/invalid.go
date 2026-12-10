package compilefail

import (
	"github.com/alexchangmy/anvil/diagnostics"
	h "github.com/alexchangmy/anvil/http"
)

var route = h.DefineRoute(h.RouteSpec{ID: "diagnostics", Method: h.GET, Access: h.Public}, h.StaticPath("/status"))
var _ = diagnostics.Route[int](nil, route, diagnostics.Status)
