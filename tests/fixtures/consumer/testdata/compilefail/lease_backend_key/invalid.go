package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/lease"
	"time"
)

func wrong(b lease.Backend, k cache.EntryKey, owner lease.Owner) {
	_, _ = b.LeaseAcquire(context.Background(), k, owner, time.Second)
}
