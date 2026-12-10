package having_nullable

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

var _ = expr.GtValue(expr.Sum(models.Orders.TotalCents), value.Null[decimal.Decimal]())
