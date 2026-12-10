package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/windowqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapSelected(windowqueries.Rankings.Number, expr.PercentRank(expr.WindowFor(rows.ModelScope(models.Orders.Query()))))
