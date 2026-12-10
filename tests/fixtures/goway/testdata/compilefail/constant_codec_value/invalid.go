package constant_codec_value

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type A struct{}

var _ = expr.Constant[A](codec.Bool[bool](), "x")
