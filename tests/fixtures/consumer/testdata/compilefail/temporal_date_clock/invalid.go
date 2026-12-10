package invalid

import (
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.Hour(expr.Value(f.Date))
}
