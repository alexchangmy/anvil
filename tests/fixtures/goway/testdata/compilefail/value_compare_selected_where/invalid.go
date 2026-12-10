package value_compare_selected_where

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.Where(models.Users.Query(), expr.EqualValue(expr.AsSelected(expr.Row(age)), expr.AsSelected(expr.Row(age))))
