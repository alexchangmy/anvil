package aggregate_slot_direct

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/aggregates"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func F(ctx context.Context, db database.Executor) ([]j.Parent, error) {
	r := j.Parents.Count.Using(expr.Related(j.DirectTargets, expr.Count[j.Target]()))
	return orm.All(ctx, db, j.Parents.Query().With(r, j.ParentAggregates.Total))
}
