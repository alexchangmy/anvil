package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/inputqueries"
)

var _ = orm.Eq(inputqueries.Members.Email, inputqueries.EmailInput{})
