package invalid

import (
	"anvil.test/consumer/multifactor"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

var _ = mfa.Model[multifactor.Account, model.ID[multifactor.Account]]{Lock: func(context.Context, *database.Tx, string) (value.Optional[multifactor.Account], error) {
	return value.Optional[multifactor.Account]{}, nil
}}
