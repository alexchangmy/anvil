package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.SelectValue(sensitive.Vaults.Query(), sensitive.Vaults.Token)
