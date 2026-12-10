package wrong_predicate

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

func F() { models.Orders.Query().Where(orm.Gt(models.Users.Age, 1)) }
