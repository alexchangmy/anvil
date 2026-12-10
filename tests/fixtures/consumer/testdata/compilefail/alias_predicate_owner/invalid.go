package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type leftTag struct{}
type rightTag struct{}

var a = rows.As[leftTag](models.Users.Query(), "a")
var b = rows.As[rightTag](models.Users.Query(), "b")
var selected = rows.Select(a, reports.ReferralRows,
	rows.Map(reports.ReferralRows.ID, expr.At(rows.Scope(a), models.Users.ID)))
var invalid = selected.Where(expr.Eq(expr.At(rows.Scope(b), models.Users.Email), "x"))
