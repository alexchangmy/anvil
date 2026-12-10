package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/notifying"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(recipient notifying.UserRecipient, channel notifications.Channel[models.Order, notifying.OrderPlaced]) {
	_ = notifications.Bind[models.User, model.ID[models.User], notifying.OrderPlaced](notifying.Placed, recipient, channel)
}
