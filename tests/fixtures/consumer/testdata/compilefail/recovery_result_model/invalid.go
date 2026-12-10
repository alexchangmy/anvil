package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

func bad(ctx context.Context, reset *recovering.Reset, token passwordreset.Token[recovering.Member], plain password.Plaintext) {
	var account passwords.Account
	var err error
	account, err = reset.Complete(ctx, token, plain)
	_, _ = account, err
}
