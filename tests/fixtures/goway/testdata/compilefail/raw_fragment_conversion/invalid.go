package raw_fragment_conversion

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RowExpression[models.User, int64](expr.Raw[models.User, int64]("1"))
