package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/model"
)

var _, _ = orm.RequireLocked(nil, nil, orm.Lock(models.Users.Query().Where(orm.Eq(models.Users.ID, model.ID[models.Order]{}))).NoWait())
