package phase_selected_to_row

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.RowExpression[owner, int64](expr.AsSelected(expr.Count[owner]()))
