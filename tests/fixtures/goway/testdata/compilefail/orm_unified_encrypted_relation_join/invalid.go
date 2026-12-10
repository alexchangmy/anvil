package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.JoinKeys(sensitive.Vaults.Token, sensitive.Vaults.Token)
