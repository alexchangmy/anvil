package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.TextKey(scalars.Records.Key())
