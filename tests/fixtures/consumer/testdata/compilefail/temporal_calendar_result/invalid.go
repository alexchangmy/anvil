package invalid

import (
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"

	"github.com/alexchangmy/anvil/temporal"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.Eq(expr.AddDateInterval(expr.Value(f.Date), temporal.Days(1)), temporal.Date{})
}
