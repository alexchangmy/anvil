package invalid

import (
	"anvil.test/consumer/linkqueries"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

var _, _ = orm.Compare(mutatorqueries.Members.Table, value.Set(mutatorqueries.Member{}), value.Set(mutatorqueries.Member{}), orm.Set(linkqueries.Members.Name, "wrong"))
