package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type leftTag struct{}

var a = rows.As[leftTag](models.Users.Query(), "a")
var invalid = rows.Map(reports.ReferralRows.Email, expr.At(rows.Scope(a), models.Users.Age))
