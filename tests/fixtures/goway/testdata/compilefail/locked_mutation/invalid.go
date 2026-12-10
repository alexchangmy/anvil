package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

var _, _ = orm.UpdateAll(nil, nil, orm.Lock(models.Users.Query()), orm.Set(models.Users.Email, "x"))
