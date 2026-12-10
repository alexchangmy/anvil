package derived_aggregate_selected

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.SumRow(expr.AsSelected(expr.Sum(models.Users.Age)))
