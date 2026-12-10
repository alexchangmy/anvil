package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Eq[models.User, int64](expr.Count[models.User](), 1)
