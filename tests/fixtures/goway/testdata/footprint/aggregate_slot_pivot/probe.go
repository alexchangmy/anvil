package aggregate_slot_pivot

import (
	j "anvil.test/goway/models/aggregates"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func F(ctx context.Context, db database.Executor) ([]j.Parent, error) {
	r := j.Parents.Count.Using(expr.Related(orm.Pivot(j.Peers), expr.CountDistinctField(j.Pivots.Role)))
	return orm.All(ctx, db, j.Parents.Query().With(r))
}
