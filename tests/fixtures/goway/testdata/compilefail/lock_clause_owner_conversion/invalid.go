package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.LockedQuery[models.User](orm.Lock(models.Orders.Query()))
