package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var invalid = rows.GroupBy(rows.Select(rows.From(models.Users.Query()), reports.UserSummaries), expr.Group(expr.Value(models.Orders.BuyerID)))
