package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.OnConflict[models.User](orm.ConflictKey(models.Orders.Key()))
