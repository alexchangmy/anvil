package comparisonqueries_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestAliasedScalarWindowSQLParity(t *testing.T) {
	q := models.Users.Query()
	a := rows.AsRecord[thresholdAlias](rows.CTE("adult_threshold", rows.ModelRecord(q.Where(orm.Gt(models.Users.Age, 20)))), "threshold")
	age := expr.At(rows.Scope(a), models.Users.Age)
	selected := rows.LimitScalar(rows.OffsetScalar(rows.OrderScalar(rows.SelectScalar(a, expr.AsSelected(expr.Row(age))), expr.Asc(age)), 1), 1)
	got, err := orm.Compile(expr.Where(q, expr.Equal(expr.NullableRow(expr.Value(models.Users.Age)), rows.ScalarRowQuery(rows.From(q), selected))))
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/comparisonqueries/scalar_clause_parity_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("frozen legacy comparison differs")
	}
}
