package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"net/http"
)

var route anvilhttp.RouteID
var _ = anvilhttp.DefineMiddleware(route, func(next http.Handler) (http.Handler, error) { return next, nil })
