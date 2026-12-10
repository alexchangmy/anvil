package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.WindowFor(rows.ModelScope(models.Users.Query())).OrderBy(expr.Desc(expr.Value(models.Orders.TotalCents)))
