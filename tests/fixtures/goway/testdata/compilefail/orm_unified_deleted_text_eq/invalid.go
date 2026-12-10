package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.TextEq(models.Users.Email, "a")
