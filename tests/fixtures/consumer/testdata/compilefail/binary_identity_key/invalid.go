package compilefail

import (
	"anvil.test/consumer/binarymodels"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.Key[binarymodels.Record, binarymodels.Payload]
