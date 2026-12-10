package constant_owner

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type A struct{}
type B struct{}

var _ expr.RowExpression[B, string] = expr.Constant[A](codec.String[string](), "x")
