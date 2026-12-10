package expr

import (
	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// OrderedScalar is the shared ordered row-value constraint.
//
// Example: func less[V expr.OrderedScalar](v V) V { return v }
type OrderedScalar interface{ orderedScalar }

// AnvilRowValue exposes validated row metadata without admitting selected values.
//
// Example: expr.AnvilRowValue(e, seal)
func AnvilRowValue[S, V any](e RowValue[S, V], seal sqlowner.ExpressionSeal) ormcore.Expression {
	if !seal.Valid() {
		return ormcore.Expression{Err: ormcore.Invalid("invalid SQL owner capability")}
	}
	return rowInput(e).data.core
}

// AnvilSelectedColumn retains concrete value codecs across a subquery boundary.
//
// Example: expr.AnvilSelectedColumn(e, seal)
func AnvilSelectedColumn[S, V any](e Selected[S, V], seal sqlowner.ExpressionSeal) ormcore.Column[V] {
	if !seal.Valid() {
		return ormcore.Column[V]{Err: ormcore.Invalid("invalid SQL owner capability")}
	}
	return e.data.column
}

// AnvilRowExpression constructs a validated row-phase SQL value.
//
// Example: expr.AnvilRowExpression[User](core, column, seal)
func AnvilRowExpression[S, V any](core ormcore.Expression, column ormcore.Column[V], seal sqlowner.ExpressionSeal) RowExpression[S, V] {
	if !seal.Valid() {
		return RowExpression[S, V]{data: rowData[V]{core: ormcore.Expression{Err: ormcore.Invalid("invalid SQL owner capability")}}}
	}
	return RowExpression[S, V]{data: rowData[V]{core: core, column: column}}
}

// AnvilSelectedValue constructs a validated selected-phase SQL value.
//
// Example: expr.AnvilSelectedValue[User](core, column, seal)
func AnvilSelectedValue[S, V any](core ormcore.Expression, column ormcore.Column[V], seal sqlowner.ExpressionSeal) Selected[S, V] {
	if !seal.Valid() {
		return Selected[S, V]{data: rowData[V]{core: ormcore.Expression{Err: ormcore.Invalid("invalid SQL owner capability")}}}
	}
	return Selected[S, V]{data: rowData[V]{core: core, column: column}}
}

// AnvilPredicateValue constructs a validated scoped SQL condition.
//
// Example: expr.AnvilPredicateValue[User](core, seal)
func AnvilPredicateValue[S any](core ormcore.Predicate, seal sqlowner.ExpressionSeal) Predicate[S] {
	if !seal.Valid() {
		return Predicate[S]{core: ormcore.Predicate{Err: ormcore.Invalid("invalid SQL owner capability")}}
	}
	return Predicate[S]{core: core}
}

// Not negates a row condition while preserving SQL NULL semantics.
//
// Example: expr.Not(p)
func Not[S any](p Predicate[S]) Predicate[S] {
	return Predicate[S]{core: ormcore.NegatePredicate(p.core)}
}
