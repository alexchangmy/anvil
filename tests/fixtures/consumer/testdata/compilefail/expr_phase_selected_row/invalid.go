package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var selected = expr.AsSelected(expr.TextRow(models.Users.Email))
var invalid = expr.Eq[models.User, string](selected, "Ada")
