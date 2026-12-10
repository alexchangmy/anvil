package windowqueries_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestWindowReportSQLParity(t *testing.T) {
	got, err := rows.CompileRead(rows.Read(ranking()))
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/windowqueries/orm_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("frozen legacy comparison differs")
	}
}
