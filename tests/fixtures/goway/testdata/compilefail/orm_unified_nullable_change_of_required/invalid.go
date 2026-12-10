package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func f(ch orm.Changes[models.User]) {
	_, _ = orm.NullableChangeOf(ch, models.Users.Email)
}
