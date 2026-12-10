package json_draft_payload

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	value "github.com/alexchangmy/anvil/value"
)

var _ = orm.Set(c.Records.Settings, value.JSON[string]{})
