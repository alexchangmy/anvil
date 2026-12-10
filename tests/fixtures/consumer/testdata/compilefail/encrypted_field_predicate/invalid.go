package invalid

import (
	"anvil.test/consumer/vault"
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/database/orm"
)

func bad() { _ = orm.Eq(vault.Entries.Token, encrypted.NewText("x")) }
