package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.InsertFrom(rows.From(models.Users.Query()), models.Users.Query()).Values(orm.Set(models.Orders.TotalCents, 1))
