package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.OnConflict[models.User]().DoNothing().Where(orm.Eq(models.Orders.TotalCents, 1))
