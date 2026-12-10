package enum_ordered

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.Gt(models.Users.Status, models.StatusActive) }
