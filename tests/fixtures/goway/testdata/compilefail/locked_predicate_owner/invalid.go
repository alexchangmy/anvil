package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

var _ = orm.Lock(models.Users.Query()).Where(orm.Gt(models.Orders.TotalCents, 1))
