package invalid

import (
	"anvil.test/consumer/articles"
	"github.com/alexchangmy/anvil/translations"
)

// Descriptors bind the complete runtime, never an individual manager.
func invalid(manager *translations.Manager) {
	_ = articles.ArticleSlots.From(manager)
}
