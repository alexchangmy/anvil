package invalid

import (
	"anvil.test/consumer/jsonqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid() { _ = orm.ContainsElement(jsonqueries.Documents.Tags, 3) }
