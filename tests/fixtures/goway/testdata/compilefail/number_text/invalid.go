package number_text

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.Contains(models.Orders.TotalCents, "x") }
