package invalid

import (
	"anvil.test/consumer/inputqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type alias struct{}

var source = rows.As[alias](inputqueries.Members.Query(), "other")
var _ = orm.ConflictSet(expr.At(rows.Scope(source), inputqueries.Members.Email), inputqueries.EmailInput{})
