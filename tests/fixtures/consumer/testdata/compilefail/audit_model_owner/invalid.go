package invalid

import (
	"anvil.test/consumer/auditqueries"
	"github.com/alexchangmy/anvil/audit/record"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid() {
	_, _ = orm.AuditRead(record.Model[auditqueries.Label, auditqueries.LabelCode]{}, auditqueries.Accounts.Email)
}
