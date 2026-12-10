package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
)

func wrong(b cache.Backend) { _, _, _ = b.Get(context.Background(), "raw-key") }
