package invalid

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm"
)

var slot orm.Many[j.Parent, j.Target]
var _ = orm.MorphManyOf(slot, orm.JoinKeys(j.Parents.ID, j.Targets.ID), j.Pivots.Kind)
