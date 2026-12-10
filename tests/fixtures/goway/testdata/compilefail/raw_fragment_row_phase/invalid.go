package raw_fragment_row_phase

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Where(models.Users.Query(), expr.Raw[models.User, bool]("true"))
