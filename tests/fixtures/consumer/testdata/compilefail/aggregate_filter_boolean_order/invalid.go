package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.GtValue(expr.Filter(expr.Exists[models.Order](), expr.ModelPredicate(orm.Gt(models.Orders.TotalCents, 0))), true)
