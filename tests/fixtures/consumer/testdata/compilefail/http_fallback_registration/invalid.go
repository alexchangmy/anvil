package invalid

import h "github.com/alexchangmy/anvil/http"

func wrong(router *h.Router, route h.RouteRegistration) { router.WithFallbacks(route) }
