package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Gt(models.Users.Email, 1)
