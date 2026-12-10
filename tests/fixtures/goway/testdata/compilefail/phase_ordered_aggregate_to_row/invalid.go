package phase_ordered_aggregate_to_row

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.OrderedRowExpression[owner, int64](expr.Count[owner]())
