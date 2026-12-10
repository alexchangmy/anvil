package invalid

import (
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/storage"
)

func invalid(stores *cache.Stores) { _, _ = stores.Store(storage.DiskID("default")) }
