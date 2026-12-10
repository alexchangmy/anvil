package invalid

import (
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.Eq(expr.Second(expr.Value(f.Clock)), 1)
}
