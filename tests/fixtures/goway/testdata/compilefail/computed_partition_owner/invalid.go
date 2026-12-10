package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.WindowFor(rows.ModelScope(models.Users.Query())).PartitionBy(expr.Group(expr.Param(models.Orders.TotalCents, 1)))
