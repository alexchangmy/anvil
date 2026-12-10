package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var scalar = rows.Values(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
var combined = rows.UnionAllValues(scalar, scalar)

var otherInput = rows.Values(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Email)))))
var other = rows.UnionAllValues(otherInput, otherInput)
var invalid = rows.DistinctOnValueSet(combined, expr.Key(expr.AsSelected(expr.Row(other.Value()))))
