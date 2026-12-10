package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Filter(expr.Sum(models.Orders.TotalCents), expr.ModelPredicate(orm.Gt(models.Orders.TotalCents, "1")))
