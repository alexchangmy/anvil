package coalesce_fallback_nullable

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Coalesce(expr.Value(models.Users.Nickname), expr.Value(models.Users.Nickname))
