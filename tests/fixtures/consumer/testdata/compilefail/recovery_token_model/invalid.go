package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

func bad(ctx context.Context, reset *recovering.Reset, other passwordreset.Token[struct{}], plain password.Plaintext) {
	reset.Complete(ctx, other, plain)
}
