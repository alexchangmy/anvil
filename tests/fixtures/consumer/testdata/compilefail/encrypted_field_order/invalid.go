package invalid

import (
	"anvil.test/consumer/vault"
	"github.com/alexchangmy/anvil/database/orm"
)

func bad() { _ = orm.Asc(vault.Entries.Token) }
