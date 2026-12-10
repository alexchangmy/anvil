package keyqueries_test

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"errors"
	"testing"

	"anvil.test/consumer/internal/queryfixture"
	"anvil.test/consumer/keyqueries"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	rowset "github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/fault"
)

var buckets = keyqueries.Buckets

func TestComputedKeyContracts(t *testing.T) {
	u := models.Users
	base := models.Users.Query()
	bucket := expr.When(expr.ModelPredicate(orm.Gt(u.Age, 20)), expr.Param(u.Age, 1)).Else(expr.Param(u.Age, 0))
	selected := expr.AsSelected(bucket)
	window := expr.WindowFor(rowset.ModelScope(base)).PartitionByValues(expr.Key(selected)).OrderBy(expr.Asc(expr.Value(u.Age)))
	if _, err := rowset.CompileRead(rowset.ReadScalar(rowset.SelectScalar(rowset.From(base), expr.RowNumber(window)))); err != nil {
		t.Fatal(err)
	}
	if _, err := rowset.CompileRead(rowset.Read(rowset.OrderBy(rowset.DistinctOnValues(rowset.FromModel(base), expr.Key(selected)), expr.Asc(bucket), expr.Asc(expr.Value(u.Age))))); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []rowset.Scalar[models.User, int]{
		rowset.GroupByScalar(rowset.SelectScalar(rowset.From(base), expr.AsSelected(expr.Row(expr.Value(u.Age)))), expr.Group(bucket)),
		rowset.GroupByScalar(rowset.SelectScalar(rowset.From(base), expr.AsSelected(bucket)), expr.Group(bucket), expr.Group(bucket)),
		rowset.OrderScalar(rowset.DistinctOnScalar(rowset.SelectScalar(rowset.From(base), expr.AsSelected(bucket)), expr.Group(bucket)), expr.Asc(expr.Value(u.Age))),
		rowset.DistinctOnScalarValues(rowset.SelectScalar(rowset.From(base), expr.AsSelected(bucket))),
	} {
		if _, err := rowset.ReadScalar(invalid).All(t.Context(), queryfixture.NoQueries(t)); !errors.Is(err, fault.Invalid) {
			t.Fatal("invalid key reached execution", err)
		}
	}
	count := expr.Count[models.User]()
	invalidWindow := expr.WindowFor(rowset.ModelScope(base)).PartitionByValues(expr.Key(expr.RowNumber(expr.WindowFor(rowset.ModelScope(base)))))
	if _, err := rowset.ReadScalar(rowset.SelectScalar(rowset.From(base), expr.Over(count, invalidWindow))).All(t.Context(), queryfixture.NoQueries(t)); !errors.Is(err, fault.Invalid) {
		t.Fatal("nested window partition reached execution", err)
	}
	testComputedCursorKey(t)
}
