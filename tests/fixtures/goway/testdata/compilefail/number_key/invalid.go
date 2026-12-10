package number_key

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.NumberKey(models.Orders.Key()) }
