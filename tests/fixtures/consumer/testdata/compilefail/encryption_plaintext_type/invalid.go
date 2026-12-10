package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/encryption"
)

func wrong(ctx context.Context, keys *encryption.Keyring, owner encryption.Context) {
	_, _ = keys.Encrypt(ctx, owner, "raw string")
}
