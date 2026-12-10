package selected_boolean_order

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.OrderValue(expr.AsSelected(expr.Exists[models.User]()))
