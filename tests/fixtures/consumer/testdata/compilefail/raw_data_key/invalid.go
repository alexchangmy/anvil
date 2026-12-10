package invalid

import (
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(k cache.EntryKey) { _, _ = raw.FromDataKey(k) }
