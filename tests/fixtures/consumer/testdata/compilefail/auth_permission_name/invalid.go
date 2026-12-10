package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
)

var scope auth.AccessScopeName = "accounts.view"
var _ = auth.DefinePermission(scope, func(context.Context, models.User) (bool, error) { return true, nil })
