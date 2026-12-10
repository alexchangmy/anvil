package invalid

import (
	m "anvil.test/goway/models"
	orm "github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.InsertMany(nil, nil, m.Users.Table, [][]orm.Assignment[m.Order]{})
