package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var name = expr.TextRow(models.Users.Email)
var invalid = expr.NullableEq[models.User, string](name, "Ada")
