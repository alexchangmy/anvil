package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/value"
)

var invalid = orm.IContains(reporting.MemberModels.Nickname, value.Of("name"))
