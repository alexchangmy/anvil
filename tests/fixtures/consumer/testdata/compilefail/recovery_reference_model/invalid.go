package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"context"
)

func bad(ctx context.Context, reset *recovering.Reset, account passwords.Account) {
	reset.Issue(ctx, passwords.AccountIdentity.ReferenceOf(account))
}
