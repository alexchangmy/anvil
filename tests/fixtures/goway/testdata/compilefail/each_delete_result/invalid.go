package invalid

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	v, _ := orm.DeleteEach(ctx, db, models.Orders.Query(), 10)
	var wrong []models.User = v
	_ = wrong
}
