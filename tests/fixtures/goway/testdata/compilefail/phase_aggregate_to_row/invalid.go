package phase_aggregate_to_row

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type owner struct{}

var _ = expr.RowExpression[owner, bool](expr.Exists[owner]())
