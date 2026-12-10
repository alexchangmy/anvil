package aggregate_filter_nullable

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

var _ = expr.GtValue(expr.Filter(expr.Sum(models.Orders.TotalCents), expr.Eq(expr.Value(models.Orders.TotalCents), 0)), value.Of(decimal.FromInt64(1)))
