package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Eq(sensitive.Vaults.Token, encrypted.NewText("secret"))
