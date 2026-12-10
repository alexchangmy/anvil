package invalid

import (
	"anvil.test/consumer/auditqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Auditing(auditqueries.Accounts.Table, auditqueries.LabelPolicy)
