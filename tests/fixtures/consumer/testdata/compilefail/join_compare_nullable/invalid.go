package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type aTag struct{}
type bTag struct{}

var a = rows.As[aTag](models.Users.Query(), "a")
var b = rows.As[bTag](models.Users.Query(), "b")
var af = rows.Scope(a)
var bf = rows.Scope(b)
var _ = rows.OnEqual(expr.At(af, models.Users.Nickname), expr.At(bf, models.Users.Email))
