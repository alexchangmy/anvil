package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Has(models.UserRelations.Orders, orm.Gt(models.Users.Age, 18))
