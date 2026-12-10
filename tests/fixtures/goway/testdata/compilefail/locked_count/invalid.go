package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

var _, _ = orm.Count(nil, nil, orm.Lock(models.Users.Query()))
