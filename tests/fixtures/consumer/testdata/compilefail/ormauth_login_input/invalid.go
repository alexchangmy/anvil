package invalid

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/ormauth"
)

func bad() {
	var _ auth.PasswordModel[passwords.Account, int] = ormauth.PasswordModel(nil, passwords.AccountRecords.Table, passwords.AccountRecords.Email, passwords.AccountRecords.Digest)
}
