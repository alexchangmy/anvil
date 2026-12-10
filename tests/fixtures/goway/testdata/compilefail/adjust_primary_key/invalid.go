package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Decrement(orm.NumberKey(h.Members.ID), 1)
