package mutator_owner

import (
	c "anvil.test/goway/coremodels"
	u "anvil.test/goway/models"
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.InputText[u.User, c.EmailInput, c.StoredEmail] = m.Members.Email
