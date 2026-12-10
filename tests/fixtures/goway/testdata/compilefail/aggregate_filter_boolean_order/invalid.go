package aggregate_filter_boolean_order

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.GtValue(expr.Filter(expr.Exists[models.Order](), expr.Eq(expr.Value(models.Orders.TotalCents), 0)), true)
