package invalid

import (
	"context"

	"anvil.test/consumer/articles"
	"github.com/alexchangmy/anvil/i18n"
)

// An article slot writes only for an article.
func invalid(author articles.Author) {
	_ = articles.ArticleSlots.Title.Save(context.Background(), author, map[i18n.LocaleID]string{"en": "x"})
}
