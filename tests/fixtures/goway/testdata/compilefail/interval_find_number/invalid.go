package interval_find_number

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
)

var _, _ = orm.Find(nil, nil, c.Durations.Table, 1)
