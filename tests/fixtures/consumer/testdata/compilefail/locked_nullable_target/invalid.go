package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type left struct{}
type right struct{}

var a = rows.As[left](models.Users.Query(), "a")
var b = rows.As[right](models.Orders.Query(), "b")
var j = rows.LeftJoin(a, b, rows.On(expr.At(rows.Scope(a), models.Users.ID), expr.At(rows.Scope(b), models.Orders.BuyerID)))
var invalid = rows.ForUpdate(rows.SelectRecord(j, rows.LeftScope(j, rows.Scope(a)))).Of(rows.Target(rows.NullableRightScope(j, rows.Scope(b))))
