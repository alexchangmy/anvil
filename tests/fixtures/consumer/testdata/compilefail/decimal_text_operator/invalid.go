package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.Contains(models.LedgerEntries.Amount, "1")
