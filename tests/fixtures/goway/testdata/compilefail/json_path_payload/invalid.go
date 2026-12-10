package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/value"
)

func root() expr.JSONPath[jsonpaths.Document, jsonpaths.Preferences] {
	return expr.JSONRoot(expr.Value(jsonpaths.Documents.Settings))
}
func invalid() {
	var _ expr.RowExpression[jsonpaths.Document, value.Nullable[value.JSON[int]]] = expr.JSONOptional(expr.JSONProperty(root(), jsonpaths.Theme)).JSON()
}
