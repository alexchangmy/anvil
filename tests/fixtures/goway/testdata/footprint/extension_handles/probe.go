package probe

import (
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/metadata"
	"github.com/alexchangmy/anvil/translations"
)

type Article struct {
	ID      int64
	Title   translations.Text
	Cover   attachments.One[Article]
	Gallery attachments.Many[Article]
	SEO     metadata.Value[string]
}
type ArticleTable struct {
	orm.Table[Article, int64]
	Title   orm.Slot[Article, translations.Text]
	Cover   orm.Slot[Article, attachments.One[Article]]
	Gallery orm.Slot[Article, attachments.Many[Article]]
	SEO     orm.Slot[Article, metadata.Value[string]]
}

var Articles = orm.Define("articles", func(b orm.Builder[Article], m *Article) ArticleTable {
	return ArticleTable{orm.TableOf(b, &m.ID), orm.SlotOf(b, &m.Title), orm.SlotOf(b, &m.Cover), orm.SlotOf(b, &m.Gallery), orm.SlotOf(b, &m.SEO)}
})
