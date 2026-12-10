package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
)

func bad(scope auth.AccessScope[models.Group]) { _, _ = auth.NewAccessScopes[models.User](scope) }
