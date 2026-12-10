package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

var _, _ = orm.FirstLocked(nil, nil, orm.Lock(models.Users.Query()).NoWait().Where(orm.Eq(models.Users.ID, model.ID[models.Order]{})))
