package distinct

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Query() rows.Query[models.Order, models.Order] {
	buyer := expr.Value(models.Orders.BuyerID)
	return rows.OrderBy(rows.DistinctOn(rows.FromModel(models.Orders.Query()), expr.Group(buyer)), expr.Asc(buyer), expr.Desc(expr.Value(models.Orders.ID)))
}
func Values() rows.Query[models.Order, int64] {
	q := rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents)
	return rows.DistinctOnValues(rows.Distinct(q), expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents)))))
}
