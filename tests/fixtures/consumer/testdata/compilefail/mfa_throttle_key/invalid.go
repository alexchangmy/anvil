package invalid

import (
	"anvil.test/consumer/multifactor"
	"context"
	"github.com/alexchangmy/anvil/auth/lockout"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/database"
)

func wrong(store *mfa.Store, provider multifactor.Provider, throttle lockout.Throttle[string]) {
	_, _ = multifactor.NewFactors(store, provider, throttle, func(context.Context, *database.Tx, multifactor.Account) error { return nil })
}
