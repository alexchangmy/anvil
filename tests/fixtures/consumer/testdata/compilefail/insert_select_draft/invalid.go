package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.InsertFrom(rows.From(linkqueries.Members.Query()), linkqueries.Archives.Query()).Values(orm.Set(linkqueries.Members.Name, "wrong"))
