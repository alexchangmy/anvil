package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Group(expr.AsSelected(expr.Sum(models.Orders.TotalCents)))
