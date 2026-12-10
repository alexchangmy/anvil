package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.Rules(validation.DefineField("slug", func(a.Article) string { return "" }), a.ArticleExtensions.Title.Rule())
