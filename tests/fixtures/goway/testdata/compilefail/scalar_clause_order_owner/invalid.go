package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var selected = rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Age))))
var invalid = rows.OrderScalar(selected, expr.Asc(expr.Value(models.Orders.TotalCents)))
