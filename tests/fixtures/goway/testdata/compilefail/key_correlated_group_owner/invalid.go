package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var c = rows.Correlate(rows.From(models.Users.Query()), rows.From(models.Orders.Query()))
var scope = rows.InnerScope(c, rows.ModelScope(models.Orders.Query()))
var child = expr.At(scope, models.Orders.TotalCents)
var scalar = rows.SelectCorrelatedScalar(c, expr.AsSelected(expr.Row(child)))

var invalid = rows.GroupByCorrelatedScalar(scalar, expr.Group(expr.Value(models.Orders.TotalCents)))
