package load_query

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Run(ctx context.Context, db database.Executor, parents []models.User) ([]models.User, error) {
	q := orm.WithRelationLimits(models.Users.Query().With(models.UserRelations.Orders.With(models.OrderRelations.Buyer)), orm.RelationLimits{BatchSize: 2, MaxRows: 20, MaxDepth: 2})
	loaded, err := orm.LoadFrom(ctx, db, q, parents)
	if err != nil {
		return nil, err
	}
	return orm.LoadMissingFrom(ctx, db, q, loaded)
}
