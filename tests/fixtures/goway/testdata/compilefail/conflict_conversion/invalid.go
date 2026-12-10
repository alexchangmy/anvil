package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Conflict[models.Order](orm.OnConflict[models.User]().DoNothing())
