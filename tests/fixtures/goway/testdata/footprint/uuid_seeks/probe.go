package uuid_seeks

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/model"
)

func Run(ctx context.Context, db database.Executor, after, through model.ID[models.Order]) ([]models.Order, error) {
	return orm.All(ctx, db, expr.Where(models.Orders.Query().Where(orm.UUIDGreater(models.Orders.ID, after)), expr.UUIDLessOrEqual(expr.Value(models.Orders.ID), through)).OrderBy(orm.Asc(models.Orders.ID)).Limit(100))
}
