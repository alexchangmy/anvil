package mutation_input_predicate

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models/mutators"
)

var _ = orm.Eq(m.Members.Email, c.EmailInput{})
