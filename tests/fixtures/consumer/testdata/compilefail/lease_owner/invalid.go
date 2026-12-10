package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/lease"
)

func wrong(b lease.Backend, k lease.Key) { _, _ = b.LeaseRelease(context.Background(), k, "owner") }
