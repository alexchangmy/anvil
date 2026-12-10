package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func invalid() {
	_ = rows.MapSelected(intervalqueries.Summaries.Count, expr.AsSelected(expr.SumInterval(intervalqueries.Samples.Period)))
}
