package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.JSONType(expr.AsSelected(expr.Row(expr.Value(jsonpaths.Documents.Settings))))
}
