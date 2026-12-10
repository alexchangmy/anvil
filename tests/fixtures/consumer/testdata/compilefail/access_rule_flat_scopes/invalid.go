package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

var endpoint http.Endpoint[http.NoPath, http.NoQuery, http.NoBody, http.NoContent]
var binding http.GuardBinding[models.User]
var scopes auth.AccessScopes[models.User]
var _ = http.Authenticated(endpoint, binding, http.Scopes(scopes))
