package arithmetic_nullable_result

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = func() {
	var _ expr.Selected[models.User, int] = expr.AsSelected(expr.AddNullable(expr.NullableRow(age), expr.NullableRow(age)))
}
