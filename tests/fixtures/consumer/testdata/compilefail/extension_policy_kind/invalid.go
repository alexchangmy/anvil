package invalid

import (
	"anvil.test/consumer/articles"
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/translations"
)

// A translated slot cannot receive an attachment policy.
var _ = translations.TextOf(articles.ArticleOwner, "title", attachments.Policy{}, extensions.BindSlot(articles.Articles.Key(), articles.Articles.Title))
