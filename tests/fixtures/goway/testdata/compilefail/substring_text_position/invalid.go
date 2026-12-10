package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type other struct{}

func invalid() {
	_ = expr.SubstringAt(expr.Value(scalars.Records.Name), expr.Value(scalars.Records.Name), expr.Value(scalars.Records.Name))
}
