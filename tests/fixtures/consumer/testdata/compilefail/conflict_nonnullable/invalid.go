package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.SetNull(models.Users.Email)
