package invalid

import (
	"github.com/alexchangmy/anvil/audit/record"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

type account struct {
	ID    int
	Email string
}
type label struct{ ID int }
type fields struct {
	orm.Table[account, int]
	Email orm.Text[account, string]
}

var accounts = orm.Define("accounts", func(b orm.Builder[account], m *account) fields {
	return fields{orm.TableOf(b, &m.ID), orm.TextOf(b, &m.Email)}
})

func invalid(history record.Model[account, int]) {
	field, _ := orm.AuditRead(history, accounts.Email)
	var _ value.Optional[record.FieldChange[int]] = field
}
