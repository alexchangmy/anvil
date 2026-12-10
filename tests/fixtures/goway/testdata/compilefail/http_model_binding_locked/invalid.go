package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Keyed(orm.Lock(a.Articles.Query()), a.Articles.Key())
