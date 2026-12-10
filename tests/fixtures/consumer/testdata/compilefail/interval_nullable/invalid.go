package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.AddIntervals(expr.Value(intervalqueries.Samples.Period), expr.Value(intervalqueries.Samples.MaybePeriod))
}
