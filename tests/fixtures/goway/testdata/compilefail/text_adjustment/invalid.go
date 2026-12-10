package text_adjustment

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.Increment(models.Users.Email, 1) }
