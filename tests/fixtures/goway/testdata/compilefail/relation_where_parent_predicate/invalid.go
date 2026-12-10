package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

var _ = models.OrderRelations.Buyer.Where(orm.Gt(models.Orders.TotalCents, 1))
