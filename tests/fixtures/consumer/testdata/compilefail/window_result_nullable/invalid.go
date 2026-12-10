package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/windowqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapSelected(windowqueries.Rankings.Number, expr.Lag(expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents))), 1, expr.WindowFor(rows.ModelScope(models.Orders.Query()))))
