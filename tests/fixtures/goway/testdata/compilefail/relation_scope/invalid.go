package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

var _ = models.UserRelations.Orders.Where(orm.Gt(models.Users.Age, 18))
