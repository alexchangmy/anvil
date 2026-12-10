package orm

import (
	"github.com/alexchangmy/anvil/internal/safeerror"
	"reflect"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilRelatedValue retains validated relation ownership in a row expression.
// Example: AnvilRelatedValue(source,expression,column,sqlowner.Expressions()).
func AnvilRelatedValue[M, N, V any](source AggregateSource[M, N], expression ormcore.Expression, column ormcore.Column[V], seal sqlowner.ExpressionSeal) ormcore.Expression {
	computation := AnvilRelated(source, expression, column, seal)
	p := computation.plan
	result := ormcore.Expression{Err: p.err, Sensitive: expression.Sensitive || column.Sensitive}
	if result.Err != nil || p.aggregate == nil {
		return result
	}
	a := p.aggregate
	r := a.input.plan
	if r == nil || r.slot == nil || r.slot.owner == nil || r.slot.owner.typ != reflect.TypeFor[M]() {
		result.Err = invalid("related value requires its source model declaration")
		return result
	}
	result.Err = validateAggregateInput(a.input, r.slot.owner)
	result.Refs = []ormcore.Reference{{Scope: reflect.TypeFor[M](), Table: r.local.Table, Owner: r.slot.owner}}
	if result.Err != nil {
		return result
	}
	node, alias, group, _ := aggregateInputSelect(a, nil)
	node, err := querycore.RelatedValueSelect(node, aggregateOwner(a.input).model.Table, alias, group, r.local, a.measure)
	subquery := querycore.RelationExistence(node, r.local.Table, r.slot.owner.model.Columns)
	subquery.Err = err
	subquery.RelationCheck = func() error {
		return safeerror.Join("operation failed", validateAggregateInput(a.input, r.slot.owner), validateRelationMetadata(r, r.slot.owner))
	}
	result.Node = querycore.ScalarSubquery{Query: subquery}
	result.Err = err
	return result
}
