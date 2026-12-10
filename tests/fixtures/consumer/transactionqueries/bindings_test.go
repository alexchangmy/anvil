package transactionqueries

import (
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

func nullableRecordAt[S any](scope expr.NullableScope[S, Record]) struct {
	ID expr.Expression[S, int64, value.Nullable[int64]]
} {
	return struct {
		ID expr.Expression[S, int64, value.Nullable[int64]]
	}{expr.AtNullable(scope, Records.ID)}
}

func nullableSummaryAt[S any](scope expr.NullableScope[S, Summary]) struct {
	ID expr.RowExpression[S, value.Nullable[int64]]
} {
	return struct {
		ID expr.RowExpression[S, value.Nullable[int64]]
	}{rows.AtNullable(scope, Summaries.ID)}
}
