package invalid

import (
	"anvil.test/goway/coremodels"
	"anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Set(mutators.Members.Email, coremodels.StoredEmail("stored"))
