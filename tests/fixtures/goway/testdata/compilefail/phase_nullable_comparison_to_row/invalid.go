package phase_nullable_comparison_to_row

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.NullableOrderedRowExpression[owner, int64](expr.OrderNullableValue(expr.Nullable(expr.AsSelected(expr.Count[owner]()))))
