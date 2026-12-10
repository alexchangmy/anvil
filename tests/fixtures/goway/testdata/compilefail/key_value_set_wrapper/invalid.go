package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var scalar = rows.Values(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
var combined = rows.UnionAllValues(scalar, scalar)

type forged struct{ rows.ValueSetQuery[int] }

var invalid = rows.DistinctOnValueSet(forged{combined}, expr.Key(expr.AsSelected(expr.Row(combined.Value()))))
