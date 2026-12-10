package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	users := expr.TextValue(expr.AsSelected(expr.Row(expr.Value(models.Users.Email))))
	orders := expr.TextValueComparison[models.Order, string](users)
	_ = expr.EqValue(orders, "x")
}
