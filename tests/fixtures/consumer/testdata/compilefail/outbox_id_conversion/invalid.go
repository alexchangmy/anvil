package invalid

import (
	"anvil.test/consumer/eventqueries"
	"github.com/alexchangmy/anvil/outbox"
)

var invalid = outbox.ID[eventqueries.RecordCreated](outbox.ID[string]{})
