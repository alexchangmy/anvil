package relation_expression_pivot_target

import (
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelationPivotOrder(j.Peers, expr.Asc(expr.Negate(expr.Value(j.Targets.Rank))))
