package invalid

import (
	j "anvil.test/goway/models/joined"
)

var _ = j.Peers.WithPivot(j.TargetParent)
