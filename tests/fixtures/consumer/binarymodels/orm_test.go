package binarymodels_test

import (
	"testing"

	"anvil.test/consumer/binarymodels"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(binarymodels.Records.Table); err != nil {
		t.Fatal(err)
	}
	if err := rows.Check(binarymodels.Views.Row); err != nil {
		t.Fatal(err)
	}
}
