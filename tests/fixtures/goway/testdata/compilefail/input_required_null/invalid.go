package input_required_null

import (
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.SetNull(m.Members.Email)
