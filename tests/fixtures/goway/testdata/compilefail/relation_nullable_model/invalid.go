package relation_nullable_model

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() {
	orm.BelongsToOf(models.Orders.Buyer, models.Users.IntroducerID, models.Users.ID)
}
