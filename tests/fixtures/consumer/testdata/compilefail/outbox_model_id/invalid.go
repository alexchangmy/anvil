package invalid

import (
	"anvil.test/consumer/eventqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
	"github.com/alexchangmy/anvil/model"
)

func invalid(ctx context.Context, db *database.DB, producer *events.Outbox) {
	_, _ = eventqueries.Created.Find(ctx, db, producer, model.ID[eventqueries.RecordCreated]{})
}
