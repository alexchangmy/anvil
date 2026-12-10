package compilefail

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/testkit/factory"
)

func invalid() {
	_, _ = factory.Define[models.User, model.ID[models.User]](models.Users.Table, func(context.Context, factory.Sequence) ([]orm.Assignment[models.WriteRecord], error) {
		return []orm.Assignment[models.WriteRecord]{}, nil
	})
}
