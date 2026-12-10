package rows

import (
	"github.com/alexchangmy/anvil/internal/safeerror"

	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"github.com/alexchangmy/anvil/value"
)

// At reads a declared projection field within its named record scope. Example: rows.At(rows.LateralScope(totals),Totals.Count).
func At[S, R, V any](scope expr.Scope[S, R], field Field[R, V]) expr.RowExpression[S, V] {
	metadata := expr.AnvilScopeData(scope, sqlowner.Expressions())
	var column ormcore.Column[V]
	err := metadata.Err
	if field.core == nil || field.column == nil {
		err = safeerror.Join("operation failed", err, ormcore.Invalid("record field requires a declaration"))
	} else {
		column = field.column()
		if metadata.Owner != field.core.owner || metadata.Table == "" {
			err = safeerror.Join("operation failed", err, ormcore.Invalid("record field belongs to a different declaration"))
		}
		column.Field = querycore.FieldRef{Table: metadata.Table, Column: field.core.column.Name}
		for _, output := range metadata.Columns {
			if output.Name == field.core.column.Name {
				column.Collatable = column.Kind == codec.TypeText && !output.NonCollatable
				break
			}
		}
	}
	column.Reference = metadata.Reference
	return expr.AnvilRowExpression[S](ormcore.Expression{Node: column.Field, Refs: []ormcore.Reference{column.Reference}, Err: safeerror.Join("operation failed", err, column.Err)}, column, sqlowner.Expressions())
}

// AtNullable widens a required projection field from a nullable join side. Example: rows.AtNullable(rows.NullableRightScope(j,scope),Totals.Count).
func AtNullable[S, R, V any](scope expr.NullableScope[S, R], field Field[R, V]) expr.RowExpression[S, value.Nullable[V]] {
	s := expr.AnvilScope[S, R](expr.AnvilNullableScopeData(scope, sqlowner.Expressions()), sqlowner.Expressions())
	return expr.NullableRow(At(s, field))
}

// AtNullableValue retains one nullable layer for a nullable projection field. Example: rows.AtNullableValue(scope,Summary.Note).
func AtNullableValue[S, R, V any](scope expr.NullableScope[S, R], field Field[R, value.Nullable[V]]) expr.RowExpression[S, value.Nullable[V]] {
	s := expr.AnvilScope[S, R](expr.AnvilNullableScopeData(scope, sqlowner.Expressions()), sqlowner.Expressions())
	return At(s, field)
}
