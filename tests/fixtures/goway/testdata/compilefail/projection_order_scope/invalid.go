package projection_order_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.OrderBy(rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents), expr.DescValue(expr.Count[models.User]()))
