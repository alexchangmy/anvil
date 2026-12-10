package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Increment(h.Members.UpdatedAt, 1)
