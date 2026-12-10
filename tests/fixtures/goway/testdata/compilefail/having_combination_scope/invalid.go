package having_combination_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.HavingAnd(expr.GtValue(expr.Count[models.User](), 1), expr.GtValue(expr.Count[models.Order](), 1))
