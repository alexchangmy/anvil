package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
)

func bad() { items, _ := orm.InsertMany(nil, nil, m.Users.Table, nil); var _ []m.Order = items }
