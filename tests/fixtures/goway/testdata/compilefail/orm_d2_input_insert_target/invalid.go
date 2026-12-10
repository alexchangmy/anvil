package invalid

import (
	"anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapInsert(mutators.Members.Email, expr.Value(mutators.Members.Email))
