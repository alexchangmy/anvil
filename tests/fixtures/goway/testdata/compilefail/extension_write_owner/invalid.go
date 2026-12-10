package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/i18n"
)

func invalid(author a.Author) {
	_ = a.ArticleExtensions.Title.Save(context.Background(), author, map[i18n.LocaleID]string{"en": "x"})
}
