package relation_foreign_model

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() {
	orm.HasManyOf(models.Users.Orders, models.Users.ID, models.Users.ID)
}
