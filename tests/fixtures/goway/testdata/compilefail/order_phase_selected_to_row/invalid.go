package order_phase_selected_to_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Order[models.User](expr.DescValue(expr.Count[models.User]()))
