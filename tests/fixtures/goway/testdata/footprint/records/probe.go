package records

import (
	"anvil.test/goway/models"
	"anvil.test/goway/reporting"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type tag struct{}

func Model(ctx context.Context, db *database.DB) ([]models.Order, error) {
	a := rows.AsRecord[tag](rows.ModelRecord(models.Orders.Query().Limit(5)), "orders")
	return rows.ReadRecord(rows.SelectRecord(a, rows.Scope(a)).Where(expr.Eq(expr.At(rows.Scope(a), models.Orders.TotalCents), 0))).All(ctx, db)
}
func Projected(ctx context.Context, db *database.DB) ([]reporting.OrderRow, error) {
	a := rows.AsRecord[tag](rows.RecordOf(reporting.SelectOrders(1)), "report")
	return rows.ReadRecord(rows.SelectRecord(a, rows.Scope(a)).OrderBy(expr.Asc(rows.At(rows.Scope(a), reporting.OrderRows.Amount))).Limit(5)).All(ctx, db)
}
