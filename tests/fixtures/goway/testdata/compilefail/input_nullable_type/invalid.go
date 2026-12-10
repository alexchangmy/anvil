package mutation_input_nullable

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models/mutators"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.NullableInputText[m.Member, c.StoredLabel, c.StoredLabel] = m.Members.Note
