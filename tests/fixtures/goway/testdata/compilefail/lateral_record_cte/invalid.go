package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type tag struct{}
type other struct{}

var record = rows.ModelRecord(models.Users.Query())
var cte = rows.CTE("users_copy", record)
var source = rows.AsRecord[tag](cte, "u")
var ids = rows.SelectScalar(source, expr.AsSelected(expr.Row(expr.At(rows.Scope(source), models.Users.ID))))
var nullable = rows.SelectScalar(source, expr.AsSelected(expr.Row(expr.At(rows.Scope(source), models.Users.Nickname))))
var combined = rows.Union(record, record)
var tx = rows.TransactionCTE("claimed", rows.LockedRecord(orm.Lock(models.Users.Query())))
var a = rows.As[tag](models.Users.Query(), "a")
var b = rows.As[other](models.Orders.Query(), "b")
var c = rows.Correlate(a, b)
var invalid = rows.CTE("bad", rows.SelectCorrelatedRecord(c, rows.InnerScope(c, rows.Scope(b))))
