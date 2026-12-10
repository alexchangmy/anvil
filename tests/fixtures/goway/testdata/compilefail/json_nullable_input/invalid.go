package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	_ = expr.JSONContains(expr.Value(jsonpaths.Documents.Backup), expr.Value(jsonpaths.Documents.Settings))
}
