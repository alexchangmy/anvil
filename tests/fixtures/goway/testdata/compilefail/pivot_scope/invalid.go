package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/joined"
)

var _ = j.Peers.WherePivot(orm.Eq(j.Targets.Name, "member"))
