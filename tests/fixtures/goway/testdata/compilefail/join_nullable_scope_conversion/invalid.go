package join_nullable_scope_conversion

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type aTag struct{}
type bTag struct{}
type cTag struct{}

var a = rows.As[aTag](models.Users.Query(), "a")
var b = rows.As[bTag](models.Users.Query(), "b")
var c = rows.As[cTag](models.Users.Query(), "c")
var on = rows.On(expr.At(rows.Scope(a), models.Users.IntroducerID), expr.At(rows.Scope(b), models.Users.ID))
var j = rows.LeftJoin(a, b, on)
var _ = expr.Scope[rows.Left[rows.Alias[aTag, models.User], rows.Alias[bTag, models.User]], models.User](rows.NullableRightScope(j, rows.Scope(b)))
