package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/notifying"
	"context"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(record notifications.Record[models.Order]) {
	_, _ = notifying.Database.Decode(context.Background(), notifying.Placed, record)
}
