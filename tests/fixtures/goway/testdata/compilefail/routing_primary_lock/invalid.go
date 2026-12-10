package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.RequireLocked(ctx, db.Primary(), orm.Lock(models.Users.Query().Where(orm.Eq(models.Users.ID, models.User{}.ID))))
}
