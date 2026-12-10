package phase_nullable_row_to_selected

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/value"
)

type owner struct{}

var _ = expr.Selected[owner, value.Nullable[int64]](expr.NullableOrderedRowExpression[owner, int64]{})
