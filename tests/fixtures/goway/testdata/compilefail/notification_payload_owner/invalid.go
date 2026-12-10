package compilefail

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/notifications"
)

func invalid(binding notifications.Binding[models.User, model.ID[models.User], OrderPlaced], user models.User) {
	_, _ = binding.Capture(context.Background(), orm.IdentityOf(models.Users.Table, models.Users.Key()).ReferenceOf(user), OrderCard{}, notifications.ID[models.User]{})
}

type OrderPlaced struct{ Summary string }
type OrderCard struct{ Summary string }
