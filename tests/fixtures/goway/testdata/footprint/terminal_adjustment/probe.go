package terminal_adjustment

import (
	m "anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/decimal"
)

func Adjust(ctx context.Context, db database.Transactor) (int64, error) {
	return orm.UpdateAll(ctx, db, m.Orders.Query(), orm.Increment(m.Orders.TotalCents, 5, orm.AtMost(int64(100))))
}
func Nullable(ctx context.Context, db database.Transactor, amount, floor decimal.Decimal) (int64, error) {
	return orm.UpdateAll(ctx, db, m.LedgerEntries.Query(), orm.Decrement(m.LedgerEntries.Balance, amount, orm.AtLeast(floor)))
}
