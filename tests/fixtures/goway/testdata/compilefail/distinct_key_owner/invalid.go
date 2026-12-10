package distinct_key_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOn(rows.FromModel(models.Users.Query()), expr.Group(expr.Value(models.Orders.ID)))
