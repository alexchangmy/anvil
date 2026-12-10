package scalarqueries_test

import (
	"anvil.test/consumer/scalarqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	rowset "github.com/alexchangmy/anvil/database/orm/rows"
	"testing"
)

func TestGeographicExpressionFromConsumer(t *testing.T) {
	f := scalarqueries.Samples
	origin, err := expr.NewGeographicPoint(3.14, 101.68)
	if err != nil {
		t.Fatal(err)
	}
	distance := expr.SphericalDistance(expr.Value(f.Amount), expr.Value(f.Amount), origin)
	if _, err := rowset.CompileRead(rowset.ReadScalar(rowset.SelectScalar(rowset.From(expr.OrderBy(expr.Where(scalarqueries.Samples.Query(), expr.Lte(distance, 5000)), expr.Asc(distance), expr.Asc(expr.Value(f.ID)))), expr.AsSelected(distance)))); err != nil {
		t.Fatal(err)
	}
}
