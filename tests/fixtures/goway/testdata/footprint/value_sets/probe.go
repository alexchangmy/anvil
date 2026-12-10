package value_sets

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

func Read(ctx context.Context, db *database.DB) ([]int64, error) {
	a := rows.Values(rows.SelectScalar(rows.From(models.Orders.Query()), expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents)))))
	q := rows.ExceptAllValues(rows.UnionAllValues(a, a), rows.IntersectAllValues(a, a))
	return rows.ReadValues(q.Where(expr.Ne(q.Value(), 0)).OrderBy(expr.Asc(q.Value())).Limit(10)).All(ctx, db)
}
func Nullable(ctx context.Context, db *database.DB) ([]value.Nullable[string], error) {
	a := rows.Values(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Nickname)))))
	q := rows.UnionValues(a, a)
	return rows.ReadValues(q.OrderBy(expr.Asc(q.Value()))).All(ctx, db)
}
