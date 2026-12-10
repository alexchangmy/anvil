package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
)

func invalid(ctx context.Context, db *database.DB, bus *events.Bus) {
	_ = eventqueries.Created.AfterCommit(ctx, db, bus, eventqueries.RecordCreated{})
}
