package invalid

import (
	a "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/translations"
)

var wrong orm.Slot[a.Author, translations.Text]
var _ = a.ArticleExtensions.Title.Relation(wrong)
