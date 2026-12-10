package invalid

import (
	"anvil.test/goway/coremodels"

	"anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type alias struct{}

var source = rows.As[alias](mutators.Members.Query(), "other")
var _ = orm.ConflictSet(expr.At(rows.Scope(source), mutators.Members.Email), coremodels.EmailInput{})
