package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var parent = rows.From(models.Users.Query())
var child = rows.From(models.Orders.Query())
var c = rows.Correlate(parent, child)
var scope = rows.InnerScope(c, rows.ModelScope(models.Orders.Query()))
var record = rows.SelectCorrelatedRecord(c, scope)
var scalar = rows.SelectCorrelatedScalar(c, expr.AsSelected(expr.Row(expr.At(scope, models.Orders.ID))))
var invalid = rows.DistinctOnCorrelatedScalar(scalar, expr.Key(expr.AsSelected(expr.Row(expr.At(scope, models.Orders.ID)))))
