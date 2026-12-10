package outbox_field_id

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	c "anvil.test/goway/coremodels"
	outbox "github.com/alexchangmy/anvil/outbox"
)

var _ = orm.Set(c.Records.MessageID, outbox.ID[string]{})
