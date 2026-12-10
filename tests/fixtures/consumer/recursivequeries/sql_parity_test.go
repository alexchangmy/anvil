package recursivequeries_test

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/recursivequeries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"

	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"
)

func TestRecursiveRecordSQLParity(t *testing.T) {
	if err := orm.Check(recursivequeries.Nodes); err != nil {
		t.Fatal(err)
	}
	tree := rows.RecursiveCTE("descendants", rows.ModelRecord(models.Users.Query().Where(orm.Eq(models.Users.Age, 20))), descendants)
	alias := rows.AsRecord[resultAlias](tree, "result")
	selected := rows.SelectRecord(alias, rows.Scope(alias)).OrderBy(expr.Asc(expr.At(rows.Scope(alias), models.Users.Email)))
	if err := rows.PreflightRead(t.Context(), selected); err != nil {
		t.Fatal(err)
	}
	got, err := rows.CompileRead(selected)
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/recursivequeries/sql_parity_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("recorded SQL parity changed")
	}
}
