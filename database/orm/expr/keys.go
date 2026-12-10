package expr

import (
	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// GroupKey is a row-phase key for GROUP BY and DISTINCT ON.
//
// Example: expr.Group(expr.Value(Users.Email))
type GroupKey[S any] struct {
	rowKeyPhase [0]struct{}
	_           [0]*S
	core        ormcore.Expression
}

// ProjectionKey is a selected-phase key; it cannot enter GROUP BY.
//
// Example: expr.Key(expr.AsSelected(expr.Count[User]()))
type ProjectionKey[S any] = projectionKey[*S]

type projectionKey[S any] struct {
	selectedKeyPhase [0]struct{}
	_                [0]S
	core             ormcore.Expression
}

// SelectedOrder orders selected values through rows, never model queries.
//
// Example: expr.DescValue(count)
type SelectedOrder[S any] struct {
	selectedOrderPhase [0]struct{}
	_                  [0]*S
	core               ormcore.Order
}

// ProjectionOrder accepts row or selected ordering in a read-only rows query.
//
// Example: rows.OrderBy(q, expr.DescValue(count))
type ProjectionOrder[S any] interface{ projectionOrder(*S) ormcore.Order }

func (o Order[S]) projectionOrder(*S) ormcore.Order         { return o.core }
func (o SelectedOrder[S]) projectionOrder(*S) ormcore.Order { return o.core }

// Group constructs a row key without adding methods to columns.
//
// Example: expr.Group(v)
func Group[S, V any](v RowValue[S, V]) GroupKey[S] { return GroupKey[S]{core: rowInput(v).data.core} }

// NullsFirst places SQL NULL first.
//
// Example: expr.DescValue(count).NullsFirst()
func (o SelectedOrder[S]) NullsFirst() SelectedOrder[S] {
	o.core.Node.Nulls = querycore.NullsFirst
	return o
}

// NullsLast places SQL NULL last.
//
// Example: expr.DescValue(count).NullsLast()
func (o SelectedOrder[S]) NullsLast() SelectedOrder[S] {
	o.core.Node.Nulls = querycore.NullsLast
	return o
}

// AnvilGroup supplies validated row-key metadata to rows.
//
// Example: expr.AnvilGroup(key, seal)
func AnvilGroup[S any](key GroupKey[S], seal sqlowner.ExpressionSeal) ormcore.Expression {
	if !seal.Valid() {
		return ormcore.Expression{Err: ormcore.Invalid("invalid SQL owner capability")}
	}
	return key.core
}

// AnvilKey supplies validated selected-key metadata to rows.
//
// Example: expr.AnvilKey(key, seal)
func AnvilKey[S any](key ProjectionKey[S], seal sqlowner.ExpressionSeal) ormcore.Expression {
	if !seal.Valid() {
		return ormcore.Expression{Err: ormcore.Invalid("invalid SQL owner capability")}
	}
	return key.core
}

// AnvilProjectionOrder validates before reading an ordering descriptor.
//
// Example: expr.AnvilProjectionOrder(order, seal)
func AnvilProjectionOrder[S any](order ProjectionOrder[S], seal sqlowner.ExpressionSeal) ormcore.Order {
	if !seal.Valid() || ormcore.NilDescriptor(order) {
		return ormcore.Order{Err: ormcore.Invalid("invalid SQL owner capability or ordering")}
	}
	return order.projectionOrder(nil)
}
