package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/lease"
	"github.com/alexchangmy/anvil/ratelimit"
)

func wrong(b ratelimit.Backend, key lease.Key) {
	_, _ = b.RateLimit(context.Background(), key, ratelimit.PerSecond(1), 1)
}
