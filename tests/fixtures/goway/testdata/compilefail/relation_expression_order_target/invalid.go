package relation_expression_order_target

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelationOrder(models.UserRelations.Orders, expr.Asc(expr.Negate(expr.Value(models.Users.Age))))
