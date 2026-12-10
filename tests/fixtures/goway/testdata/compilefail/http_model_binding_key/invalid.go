package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var _ = modelbinding.ByKey(nil, orm.Keyed(a.Articles.Query(), a.Articles.Key()), func(int) string { return "" })
