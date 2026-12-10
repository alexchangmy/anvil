package derived_aggregate_promoted

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type donor struct {
	expr.RowExpression[models.User, int]
}
type forged struct{ donor }

var _ = expr.SumRow(forged{})
