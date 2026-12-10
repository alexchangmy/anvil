package compilefail

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.AllLocked(ctx, db.Primary(), orm.Lock(models.Users.Query()))
}
