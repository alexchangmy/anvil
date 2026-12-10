package derived_aggregate_foreign_scope

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.SumRow(expr.RowExpression[models.Order, int]{})))
