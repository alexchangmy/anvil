package json_ordered_comparison

import (
	c "anvil.test/goway/coremodels"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Gt(c.Records.Settings, c.Record{}.Settings)
