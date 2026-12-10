package aggregate_phase_to_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
)

var _ = expr.NullableOrderedRowExpression[models.Order, decimal.Decimal](expr.Sum(models.Orders.TotalCents))
