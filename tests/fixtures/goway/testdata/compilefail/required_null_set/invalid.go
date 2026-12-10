package required_null_set

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.SetNull(models.Orders.TotalCents) }
