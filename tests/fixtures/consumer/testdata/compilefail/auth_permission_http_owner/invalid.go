package invalid

import (
	"context"

	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

var endpoint authenticating.ProfileDeclaration
var binding http.GuardBinding[models.User]
var _ = http.Authenticated(endpoint, binding, http.AllOf(http.Permissions(auth.DefinePermission("accounts.view", func(context.Context, models.Order) (bool, error) { return true, nil }))))
