package auditqueries_test

import (
	"anvil.test/consumer/auditqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"testing"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(auditqueries.Accounts.Table, auditqueries.Labels.Table); err != nil {
		t.Fatal(err)
	}
}
