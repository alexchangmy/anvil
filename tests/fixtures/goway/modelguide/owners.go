package modelguide

import (
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/storage"
	"github.com/alexchangmy/anvil/translations"
)

// doc-example:begin generated-slot-owner
var ArticleOwner = extensions.DefineORMOwner("guide-articles", articlesIdentity, extensions.OwnerOptions{StorageModel: "guide_articles"})
var ArticleTitle = translations.TextOf(ArticleOwner, "title", translations.Options{}, extensions.BindSlot(Articles.Key(), Articles.Title))
var ArticleCover = attachments.OneOf(ArticleOwner, "cover", attachments.Policy{
	Disk: storage.DefineDisk("public"), Accepted: []storage.MediaType{"image/png"},
}, extensions.BindSlot(Articles.Key(), Articles.Cover))

// doc-example:end generated-slot-owner
