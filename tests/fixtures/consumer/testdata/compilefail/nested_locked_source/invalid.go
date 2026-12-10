package invalid

import (
	n "anvil.test/consumer/nestedbindings"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Query[n.Project] = orm.Lock(n.ProjectRecords.Query())
