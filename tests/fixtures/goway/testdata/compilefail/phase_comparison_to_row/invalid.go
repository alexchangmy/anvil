package phase_comparison_to_row

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.RowExpression[owner, int64](expr.CompareValue(expr.AsSelected(expr.Count[owner]())))
