package cte_recursive

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type tag struct{}

func Read(ctx context.Context, db *database.DB) ([]models.Order, error) {
	c := rows.RecursiveCTE("tree", rows.ModelRecord(models.Orders.Query()), func(self rows.RecursiveSelf[models.Order]) rows.RecordSource[models.Order] {
		a := rows.AsRecord[tag](self, "parent")
		return rows.SelectRecord(a, rows.Scope(a)).Where(expr.Eq(expr.At(rows.Scope(a), models.Orders.TotalCents), 0))
	})
	a := rows.AsRecord[tag](rows.CTE("dependent", c).Materialized(), "r")
	return rows.ReadRecord(rows.SelectRecord(a, rows.Scope(a)).Limit(5)).All(ctx, db)
}
func Locked(ctx context.Context, tx *database.Tx) ([]models.Order, error) {
	c := rows.TransactionCTE("claimed", rows.LockedRecord(orm.Lock(models.Orders.Query()).SkipLocked()))
	a := rows.AsTransaction[tag](c, "claim")
	return rows.SelectTransactionRecord(a, rows.TransactionScope(a)).All(ctx, tx)
}
