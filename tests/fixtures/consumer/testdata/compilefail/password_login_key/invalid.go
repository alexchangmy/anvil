package invalid

import (
	"anvil.test/consumer/passwords"
	"context"
	"github.com/alexchangmy/anvil/auth/password"
)

func bad(ctx context.Context, login *passwords.Login, plain password.Plaintext) {
	login.Authenticate(ctx, 42, plain)
}
