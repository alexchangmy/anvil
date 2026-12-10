package computed_model_order_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.OrderBy(models.Orders.Query(), expr.Asc(expr.Add(age, age)))
