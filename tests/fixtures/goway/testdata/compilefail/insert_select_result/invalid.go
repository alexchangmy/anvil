package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func invalid(ctx context.Context, db database.Transactor) {
	var result []models.Order
	result, _ = rows.InsertFrom(rows.From(models.Users.Query()), models.Users.Query()).Returning(ctx, db, 1)
	_ = result
}
