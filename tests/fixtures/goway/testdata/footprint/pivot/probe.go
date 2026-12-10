package pivot

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func F(ctx context.Context, db database.Executor) ([]j.Parent, error) {
	return orm.All(ctx, db, j.Parents.Query().With(j.Peers.WithPivot(j.PivotTarget)))
}
