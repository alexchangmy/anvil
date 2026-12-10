package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ expr.OrderedRowExpression[scalars.Record, float64] = expr.TrigramSimilarityNullable(expr.Value(scalars.Records.MaybeName), "word")
