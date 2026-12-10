package case_phase_selected_to_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Case[models.User, string](expr.ValueCase[models.User, string]{})
