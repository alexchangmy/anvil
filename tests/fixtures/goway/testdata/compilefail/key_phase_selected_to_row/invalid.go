package key_phase_selected_to_row

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.GroupKey[models.User](expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
