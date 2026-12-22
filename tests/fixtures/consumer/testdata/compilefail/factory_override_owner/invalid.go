package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/tooling"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/testkit/factory"
)

func invalid() {
	records, _ := tooling.Records()
	_, _ = records.WithStates(factory.Override(orm.Set(models.Users.Email, "member@example.test")))
}
