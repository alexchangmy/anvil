package constant_projection

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/value"
)

type A struct{}

var _ expr.RowExpression[A, string] = expr.Constant[A](codec.Nullable(codec.String[string]()), value.Null[string]())
