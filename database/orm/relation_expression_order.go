package orm

import (
	"github.com/alexchangmy/anvil/internal/safeerror"
	"reflect"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilRelationOrder validates a computed order against the actual relation target.
// Example: AnvilRelationOrder(r,o,sqlowner.Metadata()).
func AnvilRelationOrder[M, N any](r ExistenceRelation[M, N], o ormcore.Order, seal sqlowner.MetadataSeal) Order[N] {
	if !seal.Valid() {
		return Order[N]{err: invalid("invalid SQL owner capability")}
	}
	if ormcore.NilDescriptor(r) {
		return Order[N]{err: invalid("nil relation descriptor")}
	}
	plan, err := relationPredicatePlan(r.relationPlan(nil), reflect.TypeFor[M](), reflect.TypeFor[N]())
	if err != nil {
		return Order[N]{err: err}
	}
	return relationExpressionOrder[N](plan.target, o)
}

// AnvilRelationPivotOrder validates both relation owners and the concrete pivot.
// Example: AnvilRelationPivotOrder(r,o,sqlowner.Metadata()).
func AnvilRelationPivotOrder[M, N, P any](r ThroughRelation[M, N, P], o ormcore.Order, seal sqlowner.MetadataSeal) Order[P] {
	if !seal.Valid() {
		return Order[P]{err: invalid("invalid SQL owner capability")}
	}
	plan, err := relationPredicatePlan(r.plan, reflect.TypeFor[M](), reflect.TypeFor[N]())
	if err != nil {
		return Order[P]{err: err}
	}
	if plan.join == nil || plan.join.pivot.table == nil || plan.join.pivot.table.typ != reflect.TypeFor[P]() || plan.slot.pivot != reflect.TypeFor[P]() {
		return Order[P]{err: invalid("relation pivot type does not match bound metadata")}
	}
	return relationExpressionOrder[P](plan.join.pivot.table, o)
}

func relationExpressionOrder[N any](owner *tableCore, o ormcore.Order) Order[N] {
	source := ormcore.Source{Scope: reflect.TypeFor[N](), Owners: map[string]any{owner.model.Table: owner}}
	err := safeerror.Join("operation failed", o.Err, declarationCoreError(owner), ormcore.CheckReferenceSet(source, o.Refs, o.ReferenceFree))
	order := querycore.ModelOrder(o.Node)
	return Order[N]{owner: owner, core: order, err: err}
}
