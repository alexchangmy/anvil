package conflict_value

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
)

var _ = orm.Set(m.Users.Age, "thirty")
