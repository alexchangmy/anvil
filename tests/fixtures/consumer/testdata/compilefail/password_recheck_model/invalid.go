package invalid

import (
	"anvil.test/consumer/passwords"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func wrong(ctx context.Context, tx *database.Tx, provider recovering.Provider, result auth.PasswordResult[passwords.Account, model.ID[passwords.Account]]) {
	_, _ = provider.RecheckPassword(ctx, tx, result)
}
