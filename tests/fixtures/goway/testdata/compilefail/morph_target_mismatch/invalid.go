package invalid

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.MorphToOf(j.Pivots.MorphParent, orm.JoinKeys(j.Pivots.ParentID, j.Targets.ID), j.Pivots.Kind)
