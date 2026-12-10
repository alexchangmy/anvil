package rows_each

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Stream(ctx context.Context, db database.Executor, yield func(int64) error) error {
	return rows.EachRead(ctx, db, rows.Read(rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents)), yield)
}
