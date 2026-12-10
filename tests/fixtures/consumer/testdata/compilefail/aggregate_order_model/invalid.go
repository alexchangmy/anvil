package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.OrderBy(models.Orders.Query(), expr.DescValue(expr.Count[models.Order]()))
