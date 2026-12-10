package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type other struct{}

func invalid() {
	_ = expr.Where(scalars.Records.Query(), expr.GtValue(expr.OrderNullableValue(expr.YearNullableValue(expr.AsSelected(expr.Max(scalars.Records.Date)))), 2024))
}
