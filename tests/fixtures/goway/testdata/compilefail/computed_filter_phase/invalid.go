package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.CompareFilter[jsonpaths.Document, bool](expr.AsSelected(expr.JSONContains(expr.Value(jsonpaths.Documents.Settings), expr.Value(jsonpaths.Documents.Settings))))
