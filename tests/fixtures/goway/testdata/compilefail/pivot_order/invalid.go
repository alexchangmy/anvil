package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/joined"
)

var _ = j.Peers.OrderByPivot(orm.Asc(j.Targets.Name))
