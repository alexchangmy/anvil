package invalid

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	defaults := []orm.Assignment[j.Parent]{orm.Set(j.Parents.Name, "wrong")}
	_, _ = orm.AttachMany(ctx, db, j.Peers, j.Parent{}, []j.Target{}, defaults...)
}
