package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.JSONFieldOf(func(p *jsonpaths.Preferences) *string { return &p.Typo })
