package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

var endpoint authenticating.ProfileEndpoint
var scopes auth.AccessScopes[models.User]
var _ = http.ConfigureAuthenticated(endpoint, http.Scopes(scopes))
