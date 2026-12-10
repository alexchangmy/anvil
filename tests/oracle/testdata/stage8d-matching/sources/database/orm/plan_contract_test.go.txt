package orm_test

import (
	"reflect"
	"testing"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/internal/querycore"
)

func TestPlanContractsShareOneOwner(t *testing.T) {
	for _, types := range [][2]reflect.Type{
		{reflect.TypeFor[orm.Plan](), reflect.TypeFor[querycore.Plan]()},
		{reflect.TypeFor[orm.PlanNode](), reflect.TypeFor[querycore.PlanNode]()},
	} {
		if types[0] != types[1] {
			t.Fatalf("plan aliases have different owners: %v", types)
		}
	}
}
