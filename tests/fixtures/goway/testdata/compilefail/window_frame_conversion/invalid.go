package invalid

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.FramePosition(expr.Preceding(1))
