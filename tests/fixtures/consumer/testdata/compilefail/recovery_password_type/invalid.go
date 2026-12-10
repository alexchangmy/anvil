package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

func bad(ctx context.Context, reset *recovering.Reset, token passwordreset.Token[recovering.Member], hash password.Hash) {
	reset.Complete(ctx, token, hash)
}
