package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	s "anvil.test/goway/models/sensitive"
)

var _ = orm.Set(s.Accounts.Digest, "plaintext")
