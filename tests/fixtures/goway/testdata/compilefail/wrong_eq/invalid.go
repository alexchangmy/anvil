package wrong_eq

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

func F() { orm.Eq(models.Orders.TotalCents, "x") }
