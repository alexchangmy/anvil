package constant_selected_phase

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type A struct{}

var _ expr.Selected[A, bool] = expr.Constant[A](codec.Bool[bool](), true)
