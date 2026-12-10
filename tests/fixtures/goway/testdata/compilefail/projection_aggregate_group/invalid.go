package projection_aggregate_group

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.AsSelected(expr.Sum(models.Orders.TotalCents)).Group()
