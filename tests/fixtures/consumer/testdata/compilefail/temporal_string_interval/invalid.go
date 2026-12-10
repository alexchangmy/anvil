package invalid

import (
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.AddDateInterval(expr.Value(f.Date), "1 day")
}
