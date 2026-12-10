package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.Contains(models.Users.Age, "42")
