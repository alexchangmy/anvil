package key_phase_row_to_selected

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.ProjectionKey[models.User](expr.Group(expr.Value(models.Users.Age)))
