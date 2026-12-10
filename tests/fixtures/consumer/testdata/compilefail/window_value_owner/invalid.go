package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.Lag(expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents))), 1, expr.WindowFor(rows.ModelScope(models.Users.Query())))
