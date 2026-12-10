package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = models.UserLinks.Orders.Where(orm.Gt(models.Users.Age, 18))
