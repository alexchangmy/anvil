package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.ForceDeleteUsing(linkqueries.Archives.Query(), linkqueries.Members.Soft, rows.From(linkqueries.Members.Query()))
