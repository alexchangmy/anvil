package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

func invalid(branch http.GuardAlternative[models.Group]) { _ = http.AnyOf[models.User](branch) }
