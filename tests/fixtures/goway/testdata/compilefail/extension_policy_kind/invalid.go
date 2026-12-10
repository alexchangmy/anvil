package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/translations"
)

var _ = translations.TextOf(a.Owner, "title", attachments.Policy{}, extensions.BindSlot(a.Articles.Key(), a.Articles.Title))
