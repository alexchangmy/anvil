package invalid

import (
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func invalid(c orm.Changes[mutatorqueries.Member]) {
	change, _ := orm.NullableChangeOf(c, mutatorqueries.Members.Nickname)
	var _ value.Optional[string] = change.After()
}
