package expr

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// Related computes a typed relation aggregate; bind it with a slot's Using method.
//
// Example: expr.Related(source, computation)
func Related[M, N, V any](source orm.AggregateSource[M, N], computation AggregateExpression[N, V]) orm.AggregateRelation[M, V] {
	expression, column := AnvilAggregate(computation, sqlowner.Expressions())
	return orm.AnvilRelated(source, expression, column, sqlowner.Expressions())
}

// RelatedValue computes a relation aggregate per parent without a model slot.
// The aggregate keeps its own nullability: COUNT is present, an empty SUM is NULL.
//
// Example: expr.RelatedValue(source, computation)
func RelatedValue[M, N, V any](source orm.AggregateSource[M, N], computation AggregateExpression[N, V]) RowExpression[M, V] {
	expression, column := AnvilAggregate(computation, sqlowner.Expressions())
	core := orm.AnvilRelatedValue(source, expression, column, sqlowner.Expressions())
	column.Sensitive = column.Sensitive || core.Sensitive
	return AnvilRowExpression[M](core, column, sqlowner.Expressions())
}
