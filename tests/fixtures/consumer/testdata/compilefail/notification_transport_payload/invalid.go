package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/notifying"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(transport notifications.Transport[notifying.OrderPlaced]) {
	_ = notifications.Custom[models.User, notifying.OrderPlaced, notifying.OrderCard]("custom", notifying.OrderCardJSON(), nil, transport)
}
