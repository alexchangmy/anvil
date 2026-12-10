package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.JSONIndex(expr.JSONRoot(expr.Value(jsonpaths.Documents.Tags)), "zero")
}
