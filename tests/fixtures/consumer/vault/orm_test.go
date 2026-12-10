package vault_test

import (
	"testing"

	"anvil.test/consumer/vault"
	"github.com/alexchangmy/anvil/database/orm"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(vault.Entries.Table); err != nil {
		t.Fatal(err)
	}
}
