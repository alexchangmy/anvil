package transactionqueries

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestTransactionDeclarationSQLParity(t *testing.T) {
	type statement interface {
		SQL() string
		Arguments() []any
	}
	compare := func(got statement, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}

		if !oracleEqual(t, "consumer/transactionqueries/orm_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
			t.Fatal("frozen legacy comparison differs")
		}
	}
	got, err := orm.CompileLocked(orm.Lock(Records.Query().OrderBy(orm.Asc(Records.ID)).Limit(1)).SkipLocked())
	compare(got, err)
	projected := rows.Select(rows.From(Records.Query()), Summaries, rows.Map(Summaries.ID, expr.Value(Records.ID)), rows.Map(Summaries.Name, expr.Value(Records.Name)))
	got, err = rows.CompileRead(rows.Read(projected))
	compare(got, err)
}
