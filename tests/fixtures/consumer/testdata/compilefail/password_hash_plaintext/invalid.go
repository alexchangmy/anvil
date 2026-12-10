package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/auth/password"
)

func bad(ctx context.Context, hasher *password.Hasher, hash password.Hash) { hasher.Hash(ctx, hash) }
