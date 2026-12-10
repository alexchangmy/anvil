package morph

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func F(ctx context.Context, db database.Executor) ([]j.Pivot, error) {
	return orm.All(ctx, db, j.Pivots.Query().With(j.MorphParent, j.MorphTarget))
}
