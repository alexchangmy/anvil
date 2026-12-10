package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/eventqueries"
	"github.com/alexchangmy/anvil/outbox"
)

var invalid = orm.Set(eventqueries.Links.MessageID, outbox.ID[string]{})
