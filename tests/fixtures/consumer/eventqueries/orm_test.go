package eventqueries_test

import (
	"testing"

	"anvil.test/consumer/eventqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func TestORMDeclarations(t *testing.T) {
	if err := orm.Check(eventqueries.Links.Table); err != nil {
		t.Fatal(err)
	}
}
