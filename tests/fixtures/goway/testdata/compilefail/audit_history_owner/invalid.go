package invalid

import (
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/audit/record"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(history record.Model[h.KeyedMember, int64]) {
	_, _ = orm.AuditRead(history, h.Members.Name)
}
