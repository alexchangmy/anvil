package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/joined"
)

var _ = j.Peers.Where(orm.Eq(j.Pivots.Role, "admin"))
