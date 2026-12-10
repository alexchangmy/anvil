package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var key orm.Key[h.Member, int64] = h.Members.Key()
var _ = rows.MapUpdate(key, expr.Value(h.Members.ID))
