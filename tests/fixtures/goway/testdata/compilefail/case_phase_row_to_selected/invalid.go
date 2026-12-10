package case_phase_row_to_selected

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.ValueCase[models.User, string](expr.Case[models.User, string]{})
