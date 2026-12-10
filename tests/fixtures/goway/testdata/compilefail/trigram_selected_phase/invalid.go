package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TrigramMatch[scalars.Record, string](expr.AsSelected(expr.Row(expr.Value(scalars.Records.Name))), "word")
