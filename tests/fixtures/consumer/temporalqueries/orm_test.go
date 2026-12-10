package temporalqueries

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestTemporalDeclarationSQLParity(t *testing.T) {
	got, err := orm.Compile(expr.Where(Samples.Query(), expr.Eq(expr.Year(expr.Value(Samples.Date)), 2024)))
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/temporalqueries/orm_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("temporal row predicate SQL changed")
	}
	report := YearlySummary()
	got, err = rows.CompileRead(rows.Read(report))
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/temporalqueries/orm_test/2", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("temporal grouped projection SQL changed")
	}
}
