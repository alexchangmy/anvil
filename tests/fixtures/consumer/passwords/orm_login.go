package passwords

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/ormauth"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/database"
)

// doc-example:begin orm-password-login
func NewORMLogin(db *database.DB, hasher *password.Hasher, requiresMFA func(context.Context, Account) (bool, error)) (*Login, error) {
	provider := ormauth.Provider("password.accounts", db, AccountRecords.Table, func(_ context.Context, account Account) (bool, error) {
		return account.Enabled, nil
	})
	binding := ormauth.PasswordModel(db, AccountRecords.Table, AccountRecords.Email, AccountRecords.Digest)
	binding.RequiresMFA = requiresMFA
	return auth.NewPasswordLogin(provider, hasher, binding, auth.DefaultConfig())
}

// doc-example:end orm-password-login
