package binary_identity_key

import (
	c "anvil.test/goway/coremodels"
	orm "github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Key[c.Record, c.Payload]
