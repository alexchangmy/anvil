package phase_ordered_row_to_selected

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.Selected[owner, int64](expr.OrderedRowExpression[owner, int64]{})
