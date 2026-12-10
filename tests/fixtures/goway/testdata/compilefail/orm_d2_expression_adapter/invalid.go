package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Value(sensitive.Vaults.Token)
