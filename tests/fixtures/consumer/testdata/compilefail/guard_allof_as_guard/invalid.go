package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

func invalid(endpoint http.AuthenticatedEndpoint[http.NoPath, http.NoQuery, http.NoBody, models.User, http.NoContent], branch http.GuardAlternative[models.User]) {
	_ = http.ConfigureAuthenticated[http.NoPath, http.NoQuery, http.NoBody, models.User, http.NoContent](endpoint, branch)
}
