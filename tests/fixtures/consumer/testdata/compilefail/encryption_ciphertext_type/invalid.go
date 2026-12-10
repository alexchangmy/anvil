package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/encryption"
	"github.com/alexchangmy/anvil/secret"
)

func wrong(ctx context.Context, keys *encryption.Keyring, owner encryption.Context, plain secret.String) {
	_, _ = keys.Decrypt(ctx, owner, plain)
}
