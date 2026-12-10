package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.Eq(expr.JSONType(expr.Value(jsonpaths.Documents.Settings)), true)
}
