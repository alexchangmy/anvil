package binary_mutation_input

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models/mutators"
)

var _ = orm.Set(m.Members.Body, c.StoredBody{1})
