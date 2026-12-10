package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type other struct{}

func invalid() { _ = expr.Lower(expr.Value(scalars.Records.Millis)) }
