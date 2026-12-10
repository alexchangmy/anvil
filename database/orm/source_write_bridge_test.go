package orm

import (
	"testing"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

func TestSourceWriteBridgesRejectAbsentCapabilities(t *testing.T) {
	if AnvilInsertMapping[int, int](ormcore.ModelMapping{}, sqlowner.ExpressionSeal{}).core.Err == nil {
		t.Fatal("insert mapping accepted zero capability")
	}
	if AnvilUpdateMapping[int, int](ormcore.ModelMapping{}, sqlowner.ExpressionSeal{}).core.Err == nil {
		t.Fatal("update mapping accepted zero capability")
	}
	if AnvilSourceKey[int, int](ormcore.ModelMapping{}, sqlowner.ExpressionSeal{}).core.Err == nil {
		t.Fatal("source key accepted zero capability")
	}
	q := Query[int]{}
	if AnvilInsertFrom[int](q, ormcore.Source{}, sqlowner.QuerySeal{}).plan.err == nil {
		t.Fatal("insert accepted zero capability")
	}
	if AnvilUpdateFrom[int](q, ormcore.Source{}, sqlowner.QuerySeal{}).plan.err == nil {
		t.Fatal("update accepted zero capability")
	}
	if AnvilDeleteUsing[int](q, ormcore.Source{}, true, SoftDeletable[int]{}, sqlowner.QuerySeal{}).plan.err == nil {
		t.Fatal("delete accepted zero capability")
	}
}
