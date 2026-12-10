package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type other struct{}

func invalid() { _ = expr.Eq(expr.Second(expr.Value(scalars.Records.Clock)), float64(1)) }
