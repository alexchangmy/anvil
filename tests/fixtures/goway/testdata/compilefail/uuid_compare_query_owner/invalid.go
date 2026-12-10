package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

var _ = models.Users.Query().Where(orm.UUIDGreater(models.Orders.ID, model.ID[models.Order]{}))
