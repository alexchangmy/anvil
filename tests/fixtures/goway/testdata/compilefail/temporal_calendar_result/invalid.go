package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/temporal"
)

type other struct{}

func invalid() {
	_ = expr.Eq(expr.AddDateInterval(expr.Value(scalars.Records.Date), temporal.Days(1)), temporal.Date{})
}
