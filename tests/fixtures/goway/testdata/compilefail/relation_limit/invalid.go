package invalid

import (
	"anvil.test/goway/models/reads"
)

var _ = reads.MemberGroups.Limit(1)
