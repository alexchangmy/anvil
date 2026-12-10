package derived_aggregate_nullable

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/value"
)

var _ = expr.SumRow(expr.RowExpression[models.User, value.Nullable[int]]{})
