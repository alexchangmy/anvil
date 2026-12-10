package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/vault"
)

func bad() { _ = orm.Set(vault.Entries.Token, "plaintext") }
