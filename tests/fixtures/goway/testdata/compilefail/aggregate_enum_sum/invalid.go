package aggregate_enum_sum

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Sum(models.Users.Level)
