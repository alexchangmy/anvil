package relation_local_model

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() {
	orm.BelongsToOf(models.Orders.Buyer, models.Users.ID, models.Users.ID)
}
