package case_unfinished

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ expr.Selected[models.User, string] = expr.When(expr.Gt(expr.OrderRow(expr.Value(models.Users.Age)), 0), expr.Value(models.Users.Email))
