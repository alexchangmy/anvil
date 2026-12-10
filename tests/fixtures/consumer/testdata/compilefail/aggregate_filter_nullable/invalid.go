package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

var invalid = expr.GtValue(expr.Filter(expr.Sum(models.Orders.TotalCents), expr.ModelPredicate(orm.Gt(models.Orders.TotalCents, 0))), value.Of(decimal.FromInt64(1)))
