package column_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.Equal(expr.Value(models.Users.ID), expr.Value(models.Orders.BuyerID))
