package case_selected_predicate

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Eq[models.User, int64](expr.WhenValue(expr.GtValue(expr.Count[models.User](), 0), expr.AsSelected(expr.Count[models.User]())).Else(expr.AsSelected(expr.ParamOf(expr.Count[models.User](), 0))), 1)
