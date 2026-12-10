package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type other struct{}

func invalid() {
	_ = expr.Concat(expr.Value(scalars.Records.Name), expr.At(rows.Scope(rows.As[other](scalars.Records.Query(), "s")), scalars.Records.Name))
}
