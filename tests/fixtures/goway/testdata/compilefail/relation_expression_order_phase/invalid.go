package relation_expression_order_phase

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelationOrder(models.UserRelations.Orders, expr.DescValue(expr.Count[models.Order]()))
