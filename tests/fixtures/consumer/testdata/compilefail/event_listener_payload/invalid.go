package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/events"
)

func invalid() {
	_, _ = eventqueries.Created.Declare(events.Listen("wrong", func(context.Context, int) error { return nil }))
}
