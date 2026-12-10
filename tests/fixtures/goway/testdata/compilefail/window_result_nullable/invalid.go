package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var field rows.Field[struct{ N int64 }, int64]
var _ = rows.MapSelected(field, expr.Lag(expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents))), 1, expr.WindowFor(rows.ModelScope(models.Orders.Query()))))
