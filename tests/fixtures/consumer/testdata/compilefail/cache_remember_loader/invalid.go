package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(c caching.Profiles, id model.ID[mutatorqueries.Member]) {
	_, _ = c.Remember(context.Background(), id, cache.Forever(), func(context.Context) (string, error) { return "wrong", nil })
}
