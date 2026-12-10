package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.Upsert(nil, nil, models.Users.Query(), orm.OnConflict[models.Order]().DoNothing())
