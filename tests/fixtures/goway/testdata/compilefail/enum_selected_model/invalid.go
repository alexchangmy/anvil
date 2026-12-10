package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOnValues(rows.FromModel(models.Orders.Query()), expr.Key(expr.AsSelected(expr.CompareRow(expr.Value(models.Users.Status)))))
