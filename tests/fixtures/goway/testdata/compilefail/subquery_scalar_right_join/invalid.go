package subquery_scalar_right_join

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type rightSide struct{}

var left = rows.SelectScalar(rows.From(models.Users.Query().Where(orm.Gt(models.Users.Age, 18)).Limit(1).Offset(1)), expr.AsSelected(expr.Row(expr.Value(models.Users.Age))))
var right = rows.As[rightSide](models.Users.Query(), "right_user")
var on = rows.OnEqual(expr.Value(models.Users.Age), expr.At(rows.Scope(right), models.Users.Age))
var _ = rows.RightJoin[models.User, rows.Alias[rightSide, models.User]](left, right, on)
