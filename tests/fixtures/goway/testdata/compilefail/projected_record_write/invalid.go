package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
	r "anvil.test/goway/reporting"
)

var _, _ = orm.Insert(nil, nil, m.Users.Table, r.OrderRow{})
