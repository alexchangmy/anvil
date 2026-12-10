package json_predicate_owner

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	m "anvil.test/goway/models"
	value "github.com/alexchangmy/anvil/value"
)

var _ = m.Users.Query().Where(orm.Eq(c.Records.Settings, value.JSON[c.Preferences]{}))
