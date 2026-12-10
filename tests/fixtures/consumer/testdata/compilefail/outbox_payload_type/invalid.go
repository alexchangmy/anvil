package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
)

func invalid(ctx context.Context, tx *database.Tx, producer *events.Outbox) {
	_, _ = eventqueries.Created.Enqueue(ctx, tx, producer, "wrong")
}
