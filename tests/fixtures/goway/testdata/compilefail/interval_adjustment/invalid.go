package interval_adjustment

import (
	c "anvil.test/goway/coremodels"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Increment(c.Records.Period, c.Record{}.Period)
