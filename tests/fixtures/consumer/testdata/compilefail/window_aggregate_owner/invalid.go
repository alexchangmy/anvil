package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.Over(expr.Count[models.User](), expr.WindowFor(rows.ModelScope(models.Orders.Query())))
