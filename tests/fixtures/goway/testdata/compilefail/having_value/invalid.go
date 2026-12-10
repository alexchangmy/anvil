package having_value

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.GtValue(expr.Count[models.Order](), "two")
