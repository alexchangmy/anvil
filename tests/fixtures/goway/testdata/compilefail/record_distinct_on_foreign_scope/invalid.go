package record_distinct_on_foreign_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOnRecord(rows.SelectRecord(rows.From(models.Users.Query()), rows.ModelScope(models.Users.Query())), expr.Group(expr.Value(models.Orders.TotalCents)))
