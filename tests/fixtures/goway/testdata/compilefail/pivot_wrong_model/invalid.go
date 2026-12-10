package invalid

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid() { var _ orm.ThroughRelation[j.Parent, j.Target, j.Parent] = j.Peers }
