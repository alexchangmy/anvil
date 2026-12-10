package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
)

func invalid(ctx context.Context, db *database.DB, producer *events.Outbox) {
	_, _ = eventqueries.Created.Enqueue(ctx, db, producer, eventqueries.RecordCreated{})
}
