package compilefail

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/binarymodels"
	"anvil.test/consumer/linkqueries"
)

var _ = linkqueries.Members.Query().Where(orm.Eq(binarymodels.Records.Body, binarymodels.Payload{1}))
