package invalid

import (
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.Where(temporalqueries.Samples.Query(), expr.GtValue(expr.OrderNullableValue(expr.YearNullableValue(expr.AsSelected(expr.Max(f.Date)))), 2024))
}
