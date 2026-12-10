package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/auth/password"
)

func bad(ctx context.Context, hasher *password.Hasher, input password.Plaintext) {
	hasher.Check(ctx, input, "untyped stored hash")
}
