package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = models.Users.Query().Where(orm.Not(orm.Has(models.OrderRelations.Buyer)))
