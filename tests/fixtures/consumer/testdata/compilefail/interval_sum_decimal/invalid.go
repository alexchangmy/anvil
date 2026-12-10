package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
)

func invalid() {
	_ = expr.GtValue(expr.SumInterval(intervalqueries.Samples.Period), decimal.Decimal{})
}
