package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var key orm.Key[h.Member, string]
var _ = orm.Text[h.Member, string](orm.TextKey(key))
