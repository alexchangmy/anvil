package invalid

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/relation"
)

var _ = relation.Link[j.Target, j.Pivot]{Model: j.Target{}, Pivot: j.Parent{}}
