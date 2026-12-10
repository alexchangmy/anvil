package select_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func F() { rows.SelectValue(models.Orders.Query(), models.Users.Age) }
