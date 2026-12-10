package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.InsertFrom(rows.From(linkqueries.Members.Query()), linkqueries.Archives.Query()).Select(rows.MapInsert(linkqueries.Archives.Name, expr.Value(linkqueries.Groups.Name)))
