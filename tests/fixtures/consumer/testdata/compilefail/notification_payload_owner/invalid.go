package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/notifying"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(binding notifying.OrdersBinding, user models.User) {
	_, _ = binding.Capture(context.Background(), orm.IdentityOf(models.Users.Table, models.Users.Key()).ReferenceOf(user), notifying.OrderCard{}, notifications.ID[models.User]{})
}
