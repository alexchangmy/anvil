package aggregate_filter_having

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Filter(expr.Sum(models.Orders.TotalCents), expr.GtValue(expr.CountField(models.Orders.TotalCents), 0))
