package value_compare_order_bool

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.Less(expr.ParamOf(expr.Exists[models.User](), true), expr.ParamOf(expr.Exists[models.User](), false))
