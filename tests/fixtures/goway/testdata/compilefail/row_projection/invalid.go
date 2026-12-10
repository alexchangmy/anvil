package row_projection

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ expr.RowExpression[models.User, string] = expr.Row(expr.Value(models.Users.Nickname))
