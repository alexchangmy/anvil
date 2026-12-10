package decimal_float

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
)

var _ = orm.Set(m.LedgerEntries.Amount, 1.25)
