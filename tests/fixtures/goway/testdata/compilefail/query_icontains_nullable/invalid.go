package query_icontains_nullable

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
	value "github.com/alexchangmy/anvil/value"
)

var _ = orm.IContains(m.Users.Nickname, value.Of("name"))
