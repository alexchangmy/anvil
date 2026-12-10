package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.AuditPolicy[h.KeyedMember](orm.AuditPolicy[h.Member]{})
