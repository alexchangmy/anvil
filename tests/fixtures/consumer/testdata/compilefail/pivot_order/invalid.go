package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = models.UserLinks.Groups.OrderByPivot(orm.Asc(models.Groups.Name))
