package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapInsert(linkqueries.Archives.Name, expr.Value(linkqueries.Archives.Counter))
