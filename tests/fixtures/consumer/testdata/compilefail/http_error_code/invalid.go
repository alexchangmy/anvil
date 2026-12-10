package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var routeCode anvilhttp.RouteID = "seats.unavailable"
var _ = anvilhttp.DefineError(routeCode, 409, "Unavailable")
