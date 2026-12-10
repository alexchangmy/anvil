package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = models.Users.Query().Where(orm.Eq(models.Orders.TotalCents, 10))
