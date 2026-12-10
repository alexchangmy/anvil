package case_selected_row_condition

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.WhenValue(expr.Gt(expr.OrderRow(expr.Value(models.Users.Age)), 0), expr.AsSelected(expr.Count[models.User]()))
