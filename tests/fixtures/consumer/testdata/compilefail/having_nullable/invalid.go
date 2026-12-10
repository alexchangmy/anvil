package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

var invalid = expr.GtValue(expr.Sum(models.Orders.TotalCents), value.Null[decimal.Decimal]())
