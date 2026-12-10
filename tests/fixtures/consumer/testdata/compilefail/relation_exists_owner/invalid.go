package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = models.Orders.Query().Where(orm.Has(models.UserLinks.Orders))
