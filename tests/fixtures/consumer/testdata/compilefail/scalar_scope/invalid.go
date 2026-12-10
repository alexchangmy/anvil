package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var inner = rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.ID))))
var scalar = rows.ScalarRowQuery(rows.From(models.Orders.Query()), inner)
var invalid = expr.Equal(expr.NullableRow(expr.Value(models.Users.ID)), scalar)
