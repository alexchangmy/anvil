package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"time"

	"anvil.test/consumer/timequeries"
)

var _ = orm.Set(timequeries.Members.UpdatedAt, time.Time{})
