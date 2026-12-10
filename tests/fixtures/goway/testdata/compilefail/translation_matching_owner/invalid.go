package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(manager *translations.Manager, field translations.Field[a.Article, int64]) {
	predicate, _ := translations.Matching(context.Background(), manager, field, "en", "x")
	_ = a.Authors.Query().Where(predicate)
}
