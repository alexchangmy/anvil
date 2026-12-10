package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/notifying"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(binding notifying.OrdersBinding, other models.Order) {
	_, _ = binding.Capture(context.Background(), orm.IdentityOf(models.Orders.Table, models.Orders.Key()).ReferenceOf(other), notifying.OrderPlaced{}, notifications.ID[models.User]{})
}
