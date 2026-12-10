package invalid

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.HasManyThroughOf(j.Parents.Targets, orm.JoinKeys(j.Parents.ID, j.Pivots.ParentID), orm.JoinKeys(j.Targets.ParentID, j.Targets.ID))
