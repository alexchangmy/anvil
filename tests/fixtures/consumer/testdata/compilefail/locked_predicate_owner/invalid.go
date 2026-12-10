package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var _ = orm.Lock(models.Users.Query()).Where(orm.Gt(models.Orders.TotalCents, 1))
