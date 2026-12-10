package distinctqueries_test

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func TestCorrelatedDistinctOnSQLParity(t *testing.T) {
	q := models.Users.Query()
	a := rows.As[purchaseAlias](models.Orders.Query(), "purchase")
	c := rows.Correlate(rows.From(q), a)
	parent := expr.At(rows.OuterScope(c, rows.ModelScope(q)), models.Users.ID)
	scope := rows.InnerScope(c, rows.Scope(a))
	selected := rows.SelectCorrelatedScalar(c.Where(expr.Equal(expr.At(scope, models.Orders.BuyerID), parent)), expr.AsSelected(expr.Row(expr.At(scope, models.Orders.ID))))
	selected = rows.DistinctOnCorrelatedScalar(selected, expr.Group(parent)).OrderBy(expr.Asc(parent), expr.Desc(expr.At(scope, models.Orders.TotalCents)))
	got, err := orm.Compile(expr.Where(q, selected.Exists()))
	if err != nil {
		t.Fatal(err)
	}

	if !oracleEqual(t, "consumer/distinctqueries/correlated_parity_test/1", oracle.Snapshot([]any{got.SQL(), got.Arguments()})) {
		t.Fatal("frozen legacy comparison differs")
	}
}
