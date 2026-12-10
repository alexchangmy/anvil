package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = orm.Set(models.LedgerEntries.Amount, 1.25)
