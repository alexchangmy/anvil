package row_selected_phase

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type A struct{}

var _ = expr.Row(expr.AsSelected(expr.Count[A]()))
