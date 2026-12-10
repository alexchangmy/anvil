package invalid

import (
	"anvil.test/consumer/linkqueries"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ orm.InputText[linkqueries.Member, string, string] = mutatorqueries.Members.Email
