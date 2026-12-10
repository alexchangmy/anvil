package case_aggregate_condition

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.When(expr.GtValue(expr.Count[models.User](), 0), expr.Value(models.Users.Email))
