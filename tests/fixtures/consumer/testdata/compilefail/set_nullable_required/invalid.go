package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func invalid() {
	_ = orm.SetNullable(models.Users.Email, value.Of("member@example.test"))
}
