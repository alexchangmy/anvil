package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var invalid = rows.OrderBy(rows.Select(rows.From(models.Orders.Query()), reports.BuyerTotalRows), expr.DescValue(expr.Count[models.User]()))
