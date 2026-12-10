package invalid

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/database/orm"
)

func bad() { _ = orm.Like(passwords.AccountRecords.Digest, "%hash%") }
