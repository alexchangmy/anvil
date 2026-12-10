package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/redis/data"
)

func wrong(b data.Backend, k cache.EntryKey) { _, _ = b.DataExists(context.Background(), k) }
