package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
)

func bad(scopes auth.AccessScopes[models.Group]) { _ = token.IssueOptions[models.User]{Scopes: scopes} }
