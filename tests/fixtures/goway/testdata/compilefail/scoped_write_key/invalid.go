package invalid

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.Update(ctx, db, models.Users.Query(), models.Users.Key(), "wrong", orm.Set(models.Users.Email, "Ada"))
}
