package order_phase_row_to_selected

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.SelectedOrder[models.User](expr.Asc(expr.Value(models.Users.Age)))
