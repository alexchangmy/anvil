package invalid

import (
	n "anvil.test/consumer/nestedbindings"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.DirectRelation[n.Team, n.Task] = n.TeamLinks.Projects
