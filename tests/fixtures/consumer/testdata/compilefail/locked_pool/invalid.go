package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
)

var _, _ = orm.AllLocked(nil, (*database.DB)(nil), orm.Lock(models.Users.Query()))
