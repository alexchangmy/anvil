package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/metadata"
)

func invalid(manager *metadata.Manager, key metadata.Key[a.Article, int64, string]) {
	predicate, _ := metadata.Matching(context.Background(), manager, key, "x")
	_ = a.Authors.Query().Where(predicate)
}
