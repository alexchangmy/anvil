package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(counts caching.ViewCounts, id model.ID[mutatorqueries.Member], value string) {
	_ = counts.Put(context.Background(), id, value, cache.Forever())
}
