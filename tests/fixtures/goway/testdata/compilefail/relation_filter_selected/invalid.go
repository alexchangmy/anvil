package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelationFilter(models.UserRelations.Orders, expr.GtValue(expr.Count[models.Order](), 0))
