package selected_comparison_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Where(models.Users.Query(), expr.GtValue(expr.OrderValue(expr.AsSelected(expr.Count[models.User]())), 2))
