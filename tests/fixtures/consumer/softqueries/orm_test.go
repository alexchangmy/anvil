package softqueries_test

import (
	"anvil.test/consumer/softqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"testing"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(softqueries.Members.Table, softqueries.Groups.Table, softqueries.Memberships.Table); err != nil {
		t.Fatal(err)
	}
	if err := rows.Check(softqueries.MemberLabels.Row); err != nil {
		t.Fatal(err)
	}
}
