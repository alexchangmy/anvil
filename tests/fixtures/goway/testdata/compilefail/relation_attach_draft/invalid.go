package invalid

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	_, _ = orm.Attach(ctx, db, j.Peers, j.Parent{}, j.Target{}, orm.Set(j.Targets.Name, "wrong"))
}
