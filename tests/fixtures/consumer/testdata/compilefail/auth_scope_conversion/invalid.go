package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
)

func bad(scopes auth.AccessScopes[models.User]) { _ = auth.AccessScopes[models.Group](scopes) }
