package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.BelongsToOf(models.Orders.Buyer, models.Orders.BuyerID, models.Orders.ID)
