package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func root() expr.JSONPath[jsonpaths.Document, jsonpaths.Preferences] {
	return expr.JSONRoot(expr.Value(jsonpaths.Documents.Settings))
}
func invalid() {
	_ = expr.NullableEq(expr.JSONTextScalar(expr.JSONOptional(expr.JSONProperty(root(), jsonpaths.Theme)), codec.String[string]()), 42)
}
