package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
	"time"
)

var _ = orm.NullableTime[h.Member, time.Time](h.Members.DeletedAt)
