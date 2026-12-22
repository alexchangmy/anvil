package invalid

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db database.Executor) {
	_, _ = orm.FindMany(ctx, db, models.Users.Table, []int{1})
}
