package aggregate_slot_nested

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	j "anvil.test/goway/models/aggregates"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func F(ctx context.Context, db database.Executor) ([]j.Parent, error) {
	r := j.Targets.Count.Using(expr.Related(j.TargetParent, expr.Count[j.Parent]()))
	return orm.All(ctx, db, j.Parents.Query().With(j.DirectTargets.With(r)))
}
