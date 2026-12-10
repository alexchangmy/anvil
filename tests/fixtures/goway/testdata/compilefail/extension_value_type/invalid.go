package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
)

func invalid(article a.Article) { _ = a.ArticleExtensions.SEO.Save(context.Background(), article, 123) }
