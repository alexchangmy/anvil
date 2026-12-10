package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var c orm.Number[h.Member, int64]
var _ = orm.Increment(c, 1, orm.AtMost(1.0))
