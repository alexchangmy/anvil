package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
)

var _, _ = orm.UpdateAll(nil, nil, orm.Lock(models.Users.Query()), orm.Set(models.Users.Age, 20))
