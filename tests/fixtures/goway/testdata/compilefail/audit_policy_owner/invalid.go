package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Auditing(h.Members.Table, orm.AuditPolicy[h.KeyedMember]{})
