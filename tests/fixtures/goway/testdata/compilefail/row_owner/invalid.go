package row_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type Other struct{}

var _ expr.RowExpression[Other, int] = expr.Row(expr.Value(models.Users.Age))
