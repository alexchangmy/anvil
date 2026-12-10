package invalid

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.UpdateEach(ctx, db, models.Orders.Query(), 10, func(context.Context, *database.Tx, models.User) ([]orm.Assignment[models.Order], error) {
		return nil, nil
	})
}
