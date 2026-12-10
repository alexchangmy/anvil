package invalid

import (
	h "anvil.test/goway/models/hooks"
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Changes[h.Member](orm.Changes[m.Member]{})
