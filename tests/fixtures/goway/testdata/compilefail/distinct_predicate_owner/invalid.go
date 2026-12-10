package distinct_predicate_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Distinct(rows.FromModel(models.Users.Query())).Where(expr.Eq(expr.Value(models.Orders.TotalCents), 3))
