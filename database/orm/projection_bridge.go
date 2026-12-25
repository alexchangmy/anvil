package orm

import (
	"github.com/alexchangmy/anvil/internal/safeerror"
	"reflect"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilStatement retains the shared immutable inspection boundary. Example: AnvilStatement(s,sqlowner.Metadata()).
func AnvilStatement(s querycore.Statement, seal sqlowner.MetadataSeal) (Statement, error) {
	if !seal.Valid() {
		return Statement{}, invalid("invalid SQL owner capability")
	}
	return Statement{core: querycore.RetainStatement(s)}, nil
}

// AnvilPredicate retains model declaration ownership in a projection. Example: AnvilPredicate(p,sqlowner.Metadata()).
func AnvilPredicate[M any](p Predicate[M], seal sqlowner.MetadataSeal) ormcore.Predicate {
	if !seal.Valid() {
		return ormcore.Predicate{Err: invalid("invalid SQL owner capability")}
	}
	result := ormcore.Predicate{Node: querycore.PredicateNode(p.expression), Err: p.err}
	if p.owner != nil {
		result.Err = safeerror.Join("operation failed", result.Err, declarationCoreError(p.owner))
		result.Refs = []ormcore.Reference{{Scope: reflect.TypeFor[M](), Table: p.owner.model.Table, Owner: p.owner}}
	} else if p.rawScope == reflect.TypeFor[M]() {
		result.Refs = []ormcore.Reference{{Scope: p.rawScope}}
	} else {
		result.Err = safeerror.Join("operation failed", result.Err, invalid("predicate requires a model declaration"))
	}
	return result
}

// AnvilRelationPredicate validates projected child conditions at the relation owner. Example: AnvilRelationPredicate(r,ps,sqlowner.Metadata()).
func AnvilRelationPredicate[M, N any](r ExistenceRelation[M, N], ps []ormcore.Predicate, seal sqlowner.MetadataSeal) Predicate[M] {
	if !seal.Valid() {
		return Predicate[M]{err: invalid("invalid SQL owner capability")}
	}
	if ormcore.NilDescriptor(r) {
		return Predicate[M]{err: invalid("nil relation descriptor")}
	}
	plan, err := relationPredicatePlan(r.relationPlan(nil), reflect.TypeFor[M](), reflect.TypeFor[N]())
	if err != nil {
		return Predicate[M]{err: err}
	}

	predicates := make([]Predicate[N], len(ps))
	for i, p := range ps {
		predicates[i] = relationExpressionPredicate[N](plan, p)
	}
	return relationExistence[M](relationWhere(plan, predicates))
}

// AnvilRelationFilter validates expression conditions for a relation target. Example: AnvilRelationFilter(r,p,sqlowner.Metadata()).
func AnvilRelationFilter[M, N any](r ExistenceRelation[M, N], p ormcore.Predicate, seal sqlowner.MetadataSeal) Predicate[N] {
	if !seal.Valid() {
		return Predicate[N]{err: invalid("invalid SQL owner capability")}
	}
	if ormcore.NilDescriptor(r) {
		return Predicate[N]{err: invalid("nil relation descriptor")}
	}
	plan, err := relationPredicatePlan(r.relationPlan(nil), reflect.TypeFor[M](), reflect.TypeFor[N]())
	if err != nil {
		return Predicate[N]{err: err}
	}
	return relationExpressionPredicate[N](plan, p)
}
