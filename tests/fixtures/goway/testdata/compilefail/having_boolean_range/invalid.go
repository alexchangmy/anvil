package having_boolean_range

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.GtValue(expr.Exists[models.Order](), true)
