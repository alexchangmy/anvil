package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/reporting"
)

var invalid = orm.IContains(reporting.MemberModels.Name, 42)
