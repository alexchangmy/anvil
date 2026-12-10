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
	_ = expr.NullableTextLike[jsonpaths.Document, string](expr.OrderNullableRow(expr.JSONScalar(expr.JSONOptional(expr.JSONProperty(root(), jsonpaths.Quota)), codec.Decimal())), "%")
}
