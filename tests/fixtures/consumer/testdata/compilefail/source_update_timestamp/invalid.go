package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.MapUpdate(linkqueries.Memberships.UpdatedAt, expr.Value(linkqueries.Archives.UpdatedAt))
