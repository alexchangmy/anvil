package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
)

var _, _ = orm.FirstLocked(nil, nil, orm.Lock(models.Countries.Query()).SkipLocked().Where(orm.Eq(models.Countries.Name, "x")).Where(orm.Eq(models.Countries.Code, models.LocationCode("A"))))
