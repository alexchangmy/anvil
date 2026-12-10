package input_column_conversion

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.InputText[m.Member, c.StoredEmail, c.StoredEmail](m.Members.Email)
