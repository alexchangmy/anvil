package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/attribution"
	"github.com/alexchangmy/anvil/audit"
)

func invalid(ctx context.Context) { _, _ = audit.WithArea(ctx, attribution.GuardName("admin")) }
