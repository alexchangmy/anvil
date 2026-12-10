package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/events"
)

func invalid(ctx context.Context, bus *events.Bus) { _ = eventqueries.Created.Dispatch(ctx, bus, 7) }
