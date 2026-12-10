package relation_key

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() {
	orm.BelongsToOf(models.Orders.Buyer, models.Orders.BuyerID, models.Orders.ID)
}
