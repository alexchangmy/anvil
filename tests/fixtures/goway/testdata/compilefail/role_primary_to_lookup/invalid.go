package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var key orm.Primary[h.Member, int64]
var _ = orm.Key[h.Member, int64](key)
