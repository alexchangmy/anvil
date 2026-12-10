package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.ConflictSet[sensitive.Vault, encrypted.Text, encrypted.Text](sensitive.Vaults.Token, encrypted.Text{})
