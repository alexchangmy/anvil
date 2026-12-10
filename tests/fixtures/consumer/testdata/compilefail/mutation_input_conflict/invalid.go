package invalid

import (
	"anvil.test/consumer/inputqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.ConflictSet(inputqueries.Members.Email, inputqueries.StoredEmail("stored"))
