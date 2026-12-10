package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var slot orm.Through[models.User, models.Order, models.WriteRecord]
var _ = orm.ManyToManyOf(slot, orm.JoinKeys(models.Orders.BuyerID, models.Users.ID), orm.JoinKeys(models.Users.ID, models.Orders.BuyerID))
