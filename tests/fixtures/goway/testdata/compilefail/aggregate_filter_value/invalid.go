package aggregate_filter_value

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Filter(expr.Sum(models.Orders.TotalCents), expr.Gt(expr.OrderRow(expr.Value(models.Orders.TotalCents)), "1"))
