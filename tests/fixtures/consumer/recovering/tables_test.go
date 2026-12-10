package recovering_test

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/database/orm"
	"testing"
)

func TestORMDeclaration(t *testing.T) {
	if err := orm.Check(recovering.MemberRecords.Table); err != nil {
		t.Fatal(err)
	}
	if err := recovering.MemberIdentity.Validate(); err != nil {
		t.Fatal(err)
	}
}
