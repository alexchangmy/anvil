package compilefail

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(binding notifications.Binding[models.User, model.ID[models.User], OrderPlaced], other models.Order) {
	_, _ = binding.Capture(context.Background(), orm.IdentityOf(models.Orders.Table, models.Orders.Key()).ReferenceOf(other), OrderPlaced{}, notifications.ID[models.User]{})
}

type OrderPlaced struct{ Summary string }
type OrderCard struct{ Summary string }
