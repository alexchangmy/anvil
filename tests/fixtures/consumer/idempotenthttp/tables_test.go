package idempotenthttp

import (
	"testing"

	"github.com/alexchangmy/anvil/database/orm"
)

func TestORMDeclarationsAreValid(t *testing.T) {
	if err := orm.Check(Tables()...); err != nil {
		t.Fatal(err)
	}
}
