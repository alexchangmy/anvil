package aggregate_filter_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Filter[models.User](expr.Sum(models.Orders.TotalCents), expr.Eq(expr.Value(models.Users.Age), 18))
