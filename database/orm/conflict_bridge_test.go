package orm_test

import "github.com/alexchangmy/anvil/database/orm"

import (
	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"testing"
)

func TestConflictBridgesRejectAbsentCapabilities(t *testing.T) {
	if orm.AnvilConflictData(orm.Conflict[transformRow]{}, sqlowner.ExpressionSeal{}).Err == nil {
		t.Fatal("untrusted policy read")
	}
	if orm.ConflictError(orm.AnvilConflict[transformRow](ormcore.ConflictPolicy{}, sqlowner.ExpressionSeal{})) == nil {
		t.Fatal("untrusted policy construction")
	}
	if orm.ConflictUpdateError(orm.AnvilConflictUpdate[transformRow](ormcore.ConflictAssignment{}, sqlowner.ExpressionSeal{})) == nil {
		t.Fatal("untrusted assignment construction")
	}
	if orm.ConflictError(orm.AnvilConflict[transformRow](ormcore.ConflictPolicy{Owner: "application"}, sqlowner.Expressions())) == nil {
		t.Fatal("foreign policy owner")
	}
	if orm.ConflictUpdateError(orm.AnvilConflictUpdate[transformRow](ormcore.ConflictAssignment{Owner: "application"}, sqlowner.Expressions())) == nil {
		t.Fatal("foreign destination owner")
	}
}
