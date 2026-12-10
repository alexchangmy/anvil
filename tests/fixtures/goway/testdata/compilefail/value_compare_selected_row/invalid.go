package value_compare_selected_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)
var _ = expr.Equal(expr.AsSelected(expr.Count[models.User]()), expr.AsSelected(expr.Count[models.User]()))
