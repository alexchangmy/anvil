package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

var invalid = orm.Eq(models.Users.ID, model.ID[models.Order]{})
