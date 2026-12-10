package models_test

import (
	"testing"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func TestTablesReturnsOwnedDeclarations(t *testing.T) {
	first, second := models.Tables(), models.Tables()
	if len(first) != 3 || len(second) != 3 {
		t.Fatal("missing registered declarations")
	}
	first[0] = nil
	if err := orm.Check(second...); err != nil {
		t.Fatal("changing one registration list affected another", err)
	}
	if err := orm.Check(first...); err == nil {
		t.Fatal("missing declaration accepted")
	}
}
