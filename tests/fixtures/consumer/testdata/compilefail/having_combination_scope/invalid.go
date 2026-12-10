package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.HavingAnd(expr.GtValue(expr.Count[models.User](), 1), expr.GtValue(expr.Count[models.Order](), 1))
