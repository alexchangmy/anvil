package invalid

import (
	"anvil.test/consumer/caching"
	"context"
	"github.com/alexchangmy/anvil/cache"
)

func wrong(c caching.Profiles) { _, _ = c.Expire(context.Background(), "raw-member", cache.Forever()) }
