package invalid

import (
	"anvil.test/consumer/intervalqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid() { _ = orm.Like(intervalqueries.Samples.Period, "%day%") }
