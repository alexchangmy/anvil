package raw_fragment_group_phase

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Group(expr.Raw[models.User, int64]("1"))
