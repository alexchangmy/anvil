package nestedbindings_test

import (
	n "anvil.test/consumer/nestedbindings"
	"github.com/alexchangmy/anvil/database/orm"
	"testing"
)

func TestORMDeclarationsAndBindings(t *testing.T) {
	if err := orm.Check(n.TeamRecords.Table, n.ProjectRecords.Table, n.TaskRecords.Table); err != nil {
		t.Fatal(err)
	}
}
