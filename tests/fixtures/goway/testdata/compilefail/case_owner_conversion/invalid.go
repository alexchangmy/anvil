package case_owner_conversion

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Case[models.Order, string](expr.Case[models.User, string]{})
