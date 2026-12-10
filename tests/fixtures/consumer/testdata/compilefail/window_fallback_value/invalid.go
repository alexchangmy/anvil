package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.LagOr(expr.AsSelected(expr.Row(expr.Value(models.Users.Email))), 1, 123, expr.WindowFor(rows.ModelScope(models.Users.Query())))
