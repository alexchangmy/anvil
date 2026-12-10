package relation_write_sync

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func F(ctx context.Context, db database.Transactor, p j.Parent, t []j.Target) (orm.PivotChanges[j.Pivot], error) {
	return orm.Sync(ctx, db, j.Peers, p, t, []orm.Assignment[j.Pivot]{orm.Set(j.Pivots.ID, 100), orm.Set(j.Pivots.Kind, "parent"), orm.Set(j.Pivots.Role, "member")}, nil)
}
