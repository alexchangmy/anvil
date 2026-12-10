package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.JoinKeys(models.Users.Email, models.Users.Age)
