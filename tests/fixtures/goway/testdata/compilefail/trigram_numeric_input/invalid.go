package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TrigramMatch(expr.Value(scalars.Records.Latitude), 1.0)
