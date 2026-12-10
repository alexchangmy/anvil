package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var c orm.InputNumber[h.Member, int64, int64]
var _ = orm.Increment(c, 1)
