package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

var route http.Route[http.NoPath]
var binding http.GuardBinding[models.User]
var _ = http.AuthenticatedRoute(route, binding, binding.AnyActor())
