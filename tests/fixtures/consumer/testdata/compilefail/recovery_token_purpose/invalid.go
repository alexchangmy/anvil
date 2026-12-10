package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/emailverification"
	"github.com/alexchangmy/anvil/auth/password"
)

func bad(ctx context.Context, reset *recovering.Reset, other emailverification.Token[recovering.Member], plain password.Plaintext) {
	reset.Complete(ctx, other, plain)
}
