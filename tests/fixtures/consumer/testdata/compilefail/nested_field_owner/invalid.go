package invalid

import (
	n "anvil.test/consumer/nestedbindings"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Text[n.Project, n.Slug] = n.TeamRecords.Name
