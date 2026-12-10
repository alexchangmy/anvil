package invalid

import (
	"anvil.test/consumer/eventqueries"
	"github.com/alexchangmy/anvil/events"
)

var wrong = events.Topic[int](eventqueries.Created)
