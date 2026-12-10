package invalid

import (
	"anvil.test/consumer/multifactor"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/encryption"
)

func wrong(ctx context.Context, keys *encryption.Keyring, owner encryption.Context, code mfa.TOTPCode) {
	_, _ = multifactor.EncryptEnrollment(ctx, keys, owner, code)
}
