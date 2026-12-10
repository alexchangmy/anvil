package retrievalqueries_test

import (
	"anvil.test/consumer/retrievalqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"testing"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(retrievalqueries.Members.Table, retrievalqueries.Groups.Table, retrievalqueries.Memberships.Table); err != nil {
		t.Fatal(err)
	}
	if err := rows.Check(retrievalqueries.MemberLabels.Row); err != nil {
		t.Fatal(err)
	}
}
