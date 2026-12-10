package invalid

import (
	"context"

	"anvil.test/consumer/articles"
)

// A metadata slot accepts only its declared value type.
func invalid(article articles.Article) {
	_ = articles.ArticleSlots.SEO.Save(context.Background(), article, "canonical")
}
