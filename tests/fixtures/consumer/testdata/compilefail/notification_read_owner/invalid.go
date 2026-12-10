package compilefail

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(inbox notifications.Inbox[models.User, model.ID[models.User]], id notifications.ID[models.Order]) {
	_, _ = inbox.MarkRead(context.Background(), id)
}
