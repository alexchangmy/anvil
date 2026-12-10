package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.OnConflict[models.User]().DoUpdate(orm.ConflictIncoming(models.Orders.TotalCents))
