package productionprofile

import (
	"github.com/alexchangmy/anvil/database/orm"
)

// Tables exposes thin declarations for application validation.
func Tables() []orm.CheckedTable { return []orm.CheckedTable{Records.Table} }
