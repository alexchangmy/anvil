package aggregate_order_model

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.OrderBy(models.Orders.Query(), expr.DescValue(expr.Count[models.Order]()))
