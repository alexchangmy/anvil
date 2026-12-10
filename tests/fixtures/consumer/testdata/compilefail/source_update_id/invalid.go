package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MatchSource(linkqueries.Members.Key(), expr.Value(linkqueries.Archives.Key()))
