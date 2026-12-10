package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapInsert(linkqueries.Archives.UpdatedAt, expr.Value(linkqueries.Memberships.UpdatedAt))
