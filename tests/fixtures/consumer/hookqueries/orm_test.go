package hookqueries_test

import (
	"anvil.test/consumer/hookqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"testing"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(hookqueries.Members.Table, hookqueries.Logs.Table); err != nil {
		t.Fatal(err)
	}
}
