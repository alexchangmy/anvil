package invalid

import (
	s "anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Eq(s.Vaults.Token, "plaintext")
