package interval_result_phase

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/temporal"
)

type sample struct {
	ID     int64
	Period temporal.Interval
}

var period orm.Interval[sample]
var _ = expr.Where((orm.Table[sample, int64]{}).Query(), expr.GtValue(expr.SumInterval(period), temporal.Days(1)))
