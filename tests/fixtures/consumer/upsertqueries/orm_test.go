package upsertqueries_test

import (
	"testing"

	"anvil.test/consumer/upsertqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(upsertqueries.ExcludedRecords.Table); err != nil {
		t.Fatal(err)
	}
}
