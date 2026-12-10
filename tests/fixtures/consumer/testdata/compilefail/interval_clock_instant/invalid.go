package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.InstantDifference(expr.Value(intervalqueries.Samples.ClockStart), expr.Value(intervalqueries.Samples.ClockEnd))
}
