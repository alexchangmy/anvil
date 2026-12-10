package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = models.Users.Query().Where(expr.RelationFilter(models.UserRelations.Orders, expr.Gt(expr.OrderRow(expr.Value(models.Orders.TotalCents)), 0)))
