package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var _ = modelbinding.ByColumn(nil, a.Articles.Query(), a.Articles.Key(), func(int) string { return "" })
