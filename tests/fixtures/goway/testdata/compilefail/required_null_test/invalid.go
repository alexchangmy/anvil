package required_null_test

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.IsNull(models.Orders.TotalCents) }
