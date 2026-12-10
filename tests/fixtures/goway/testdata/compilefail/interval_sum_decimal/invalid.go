package interval_sum_decimal

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/temporal"
)

type sample struct {
	ID     int64
	Period temporal.Interval
}

var period orm.Interval[sample]
var _ = expr.GtValue(expr.SumInterval(period), decimal.Decimal{})
