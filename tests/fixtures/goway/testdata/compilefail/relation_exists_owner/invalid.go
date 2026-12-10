package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = models.Orders.Query().Where(orm.Has(models.UserRelations.Orders))
