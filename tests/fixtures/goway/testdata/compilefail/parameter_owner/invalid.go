package parameter_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.Where(models.Orders.Query(), expr.Eq(expr.Param(models.Users.Age, 2), 2))
