package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.IsNull(sensitive.Vaults.Token)
