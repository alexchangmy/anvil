package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/inputqueries"
)

var _ = orm.Set(inputqueries.Members.Email, inputqueries.StoredEmail("stored"))
