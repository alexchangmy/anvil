package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.ExistenceRelation[models.User, models.User] = models.UserRelations.Orders
