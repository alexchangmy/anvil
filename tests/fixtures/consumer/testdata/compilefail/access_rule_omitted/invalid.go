package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

var endpoint http.Endpoint[http.NoPath, http.NoQuery, http.NoBody, http.NoContent]
var binding http.GuardBinding[models.User]
var _ = http.Authenticated(endpoint, binding)
