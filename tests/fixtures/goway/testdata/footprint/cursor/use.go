package cursor

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Page(ctx context.Context, db database.Executor, r orm.CursorRequest[models.User]) (orm.CursorPage[models.User], error) {
	return orm.CursorPaginate(ctx, db, models.Users.Query().OrderBy(orm.Asc(models.Users.Nickname)), r)
}
