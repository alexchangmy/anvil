package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
)

var _, _ = orm.Delete(nil, nil, m.Users.Table.Query(), m.Users.Table.Key(), m.Order{}.ID)
