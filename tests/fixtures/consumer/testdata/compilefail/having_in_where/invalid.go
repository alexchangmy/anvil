package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Where(models.Orders.Query(), expr.GtValue(expr.Count[models.Order](), 1))
