package computed_group_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.GroupBy(rows.SelectValue(models.Users.Query(), models.Users.Age), expr.Group(expr.Param(models.Orders.TotalCents, 1)))
