package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid orm.HasOne[models.User, models.User] = orm.HasOneOf(models.Users.SingleOrder, models.Users.ID, models.Orders.BuyerID)
