package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RowExpression[models.User, models.Status](expr.AsSelected(expr.CompareRow(expr.Value(models.Users.Status))))
