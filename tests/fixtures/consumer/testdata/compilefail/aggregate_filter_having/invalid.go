package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Filter(expr.Sum(models.Orders.TotalCents), expr.GtValue(expr.CountField(models.Orders.TotalCents), 0))
