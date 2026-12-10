package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var invalid = rows.Select(rows.From(models.Users.Query()), reports.UserSummaries, rows.MapSelected(reports.BuyerTotalRows.Orders, expr.AsSelected(expr.Count[models.User]())))
