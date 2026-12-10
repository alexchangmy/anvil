package selected_distinct_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOnValues(rows.FromModel(models.Users.Query()), expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents)))))
