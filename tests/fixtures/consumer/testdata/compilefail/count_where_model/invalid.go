package invalid

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func invalid(ctx context.Context, db database.Executor) {
	var orders int64
	_, _ = rows.CountEach(ctx, db, models.Users.Query(), rows.CountWhere[models.Order](&orders))
}
