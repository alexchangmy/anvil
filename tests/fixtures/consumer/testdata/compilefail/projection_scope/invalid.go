package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var invalid = rows.Select(rows.From(models.Orders.Query()), reports.UserSummaries, rows.Map(reports.UserSummaries.ID, expr.Value(models.Users.ID)))
