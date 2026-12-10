package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Text[models.User, models.Status] = orm.Text[models.User, models.Status](models.Users.Status)
