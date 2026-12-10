package invalid

import (
	"anvil.test/consumer/jsonqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.CompareFilter[jsonqueries.Document, bool](expr.AsSelected(expr.JSONContains(expr.Value(jsonqueries.Documents.Settings), expr.Value(jsonqueries.Documents.Settings))))
