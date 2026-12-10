package selected_calculation_order

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var c = expr.Count[models.User]()
var _ = expr.OrderBy(models.Users.Query(), expr.AscValue(expr.AddValue(expr.AsSelected(c), expr.AsSelected(c))))
