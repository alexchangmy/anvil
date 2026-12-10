package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var needle int64
var _ = expr.TrigramSimilarity(expr.Value(scalars.Records.Name), needle)
