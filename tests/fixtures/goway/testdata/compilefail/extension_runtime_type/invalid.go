package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(m *translations.Manager) { _ = a.ArticleExtensions.From(m) }
