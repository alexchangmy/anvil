package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func bad(ctx context.Context, tx *database.Tx, sessions *recovering.Sessions, account passwords.Account) {
	sessions.RevokeAllIn(ctx, tx, passwords.AccountIdentity.ReferenceOf(account))
}
