package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.ConflictNull[sensitive.Vault, encrypted.Text](sensitive.Vaults.Backup)
