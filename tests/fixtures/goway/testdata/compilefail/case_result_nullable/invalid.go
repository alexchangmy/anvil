package case_result_nullable

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.When(expr.Gt(expr.OrderRow(expr.Value(models.Users.Age)), 0), expr.Value(models.Users.Email)).Else(expr.Value(models.Users.Nickname))
