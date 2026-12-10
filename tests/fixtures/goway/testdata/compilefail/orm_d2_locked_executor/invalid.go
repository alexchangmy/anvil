package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ex database.Executor) { _, _ = orm.AllLocked(nil, ex, orm.Lock(models.Users.Query())) }
