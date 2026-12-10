package field_in_having

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Having(rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents), expr.Eq(expr.Value(models.Orders.TotalCents), 1))
