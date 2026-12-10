package jsonqueries_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"anvil.test/consumer/jsonqueries"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestJSONNaturalKeyRelationFilterParity(t *testing.T) {
	if err := orm.Check(jsonqueries.Documents, jsonqueries.Policies, jsonqueries.DocumentLinks.Policy); err != nil {
		t.Fatal(err)
	}
	key := document(t, jsonqueries.PolicyKey{Version: 9007199254740993, Region: "apac"})

	r := jsonqueries.DocumentLinks.Policy
	id := jsonqueries.Policies.Key()
	r = r.Where(expr.RelationFilter(r, expr.Eq(expr.JSONContains(expr.Value(id), expr.Param(id, key)), true)))
	after, err := rows.CompileRead(rows.Read(rows.FromModel(jsonqueries.Documents.Query().Where(orm.Has(r)))))
	if err != nil {
		t.Fatal(err)
	}
	if !oracleEqual(t, "consumer/jsonqueries/relation_filter_test/1", oracle.Snapshot([]any{after.SQL(), after.Arguments()})) {
		t.Fatal("frozen legacy comparison differs")
	}
}
