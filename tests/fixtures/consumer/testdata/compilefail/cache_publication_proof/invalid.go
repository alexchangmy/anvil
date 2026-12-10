package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/lease"
)

func wrong(b cache.CoordinatedBackend, k cache.EntryKey, o lease.Owner) {
	_ = b.PutLeased(context.Background(), k, nil, cache.Forever(), o)
}
