package timequeries_test

import (
	"anvil.test/consumer/timequeries"
	"github.com/alexchangmy/anvil/database/orm"
	"testing"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(timequeries.Members.Table, timequeries.Manuals.Table); err != nil {
		t.Fatal(err)
	}
}
