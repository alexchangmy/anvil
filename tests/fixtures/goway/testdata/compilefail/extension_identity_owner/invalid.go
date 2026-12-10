package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.IdentityOf(a.Authors.Table, a.Articles.Key())
