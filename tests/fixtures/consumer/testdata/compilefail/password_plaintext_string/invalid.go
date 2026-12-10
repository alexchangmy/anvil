package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/auth/password"
)

func bad(ctx context.Context, hasher *password.Hasher) { hasher.Hash(ctx, "raw password") }
