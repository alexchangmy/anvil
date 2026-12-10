package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.NegateInterval(expr.AsSelected(expr.SumInterval(intervalqueries.Samples.Period)))
}
