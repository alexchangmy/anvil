package wrong_order

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

func F() { models.Orders.Query().OrderBy(orm.Desc(models.Users.Age)) }
