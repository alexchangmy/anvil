package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/lease"
)

func wrong(b cache.BatchBackend, keys []lease.Key) { _, _ = b.ForgetMany(context.Background(), keys) }
