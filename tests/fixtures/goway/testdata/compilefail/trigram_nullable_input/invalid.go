package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TrigramSimilarity[scalars.Record, string](expr.Value(scalars.Records.MaybeName), "word")
