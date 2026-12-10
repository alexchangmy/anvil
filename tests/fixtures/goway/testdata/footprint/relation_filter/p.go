package relation_filter

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func Run(ctx context.Context, ex database.Executor) ([]models.User, error) {
	r := models.UserRelations.Orders
	r = r.Where(expr.RelationFilter(r, expr.Gt(expr.OrderRow(expr.Value(models.Orders.TotalCents)), 100)))
	return orm.All(ctx, ex, models.Users.Query().Where(orm.Has(r)).With(r))
}
