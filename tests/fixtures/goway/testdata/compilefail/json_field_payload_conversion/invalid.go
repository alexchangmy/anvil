package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() { _ = expr.JSONField[jsonpaths.Preferences, int](jsonpaths.Theme) }
