package having_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Having(rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents), expr.GtValue(expr.Count[models.User](), 1))
