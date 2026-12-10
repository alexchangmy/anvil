package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/model"
)

var id model.ID[models.Order]
var _, _ = orm.Require(nil, nil, models.Users.Query().Where(orm.Eq(models.Users.ID, id)))
