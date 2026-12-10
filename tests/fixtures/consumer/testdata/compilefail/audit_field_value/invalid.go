package invalid

import (
	"anvil.test/consumer/auditqueries"
	"github.com/alexchangmy/anvil/audit/record"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

func invalid(history record.Model[auditqueries.Account, model.ID[auditqueries.Account]]) {
	field, _ := orm.AuditRead(history, auditqueries.Accounts.Email)
	var _ value.Optional[record.FieldChange[int]] = field
}
