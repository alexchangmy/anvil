package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.HasOneOf(models.Users.Introducer, models.Users.ID, models.Orders.BuyerID)
