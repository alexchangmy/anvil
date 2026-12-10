package query_icontains_value

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
)

var _ = orm.IContains(m.Users.Email, 42)
