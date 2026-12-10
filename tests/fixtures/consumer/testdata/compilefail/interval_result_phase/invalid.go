package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/temporal"
)

func invalid() {
	_ = intervalqueries.Samples.Query().Where(expr.GtValue(expr.SumInterval(intervalqueries.Samples.Period), temporal.Days(1)))
}
