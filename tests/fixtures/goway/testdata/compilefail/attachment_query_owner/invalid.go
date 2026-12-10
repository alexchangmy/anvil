package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/attachments"
)

func invalid(manager *attachments.Manager, collection attachments.Collection[a.Article, int64]) {
	predicate, _ := attachments.Matching(context.Background(), manager, collection)
	_ = a.Authors.Query().Where(predicate)
}
