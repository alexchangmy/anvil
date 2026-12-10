package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

var _ = orm.UUIDGreater(models.Orders.ID, model.ID[models.User]{})
