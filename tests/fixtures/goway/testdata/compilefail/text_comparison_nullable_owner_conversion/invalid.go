package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	users := expr.TextNullableValue(expr.AsSelected(expr.Row(expr.Value(models.Users.Nickname))))
	orders := expr.NullableTextValueComparison[models.Order, string](users)
	_ = expr.EqValue(orders, "x")
}
