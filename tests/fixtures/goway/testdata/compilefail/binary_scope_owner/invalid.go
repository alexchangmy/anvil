package binary_scope_owner

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models"
)

var _ = m.Users.Query().Where(orm.Eq(c.Records.Body, c.Payload{1}))
