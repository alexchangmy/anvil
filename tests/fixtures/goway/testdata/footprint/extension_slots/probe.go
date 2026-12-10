package probe

import (
	e "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/extensions/slots"
)

func Load(ctx context.Context, db database.Executor, runtime slots.Runtime, parents []e.Article) ([]e.Article, error) {
	return orm.LoadMissingFrom(ctx, db, e.Articles.Query().With(e.ArticleExtensions.From(runtime).All()...), parents)
}
