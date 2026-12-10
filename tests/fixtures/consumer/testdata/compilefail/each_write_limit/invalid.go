package invalid

import (
	"context"

	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.DeleteEach(ctx, db, linkqueries.Memberships.Query(), "10")
}
