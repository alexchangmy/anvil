package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = models.Users.Query().Where(orm.Has(models.UserValues.OrderCount))
