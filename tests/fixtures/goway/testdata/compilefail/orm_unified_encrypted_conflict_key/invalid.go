package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.ConflictKey(sensitive.Vaults.Token)
