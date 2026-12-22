package invalid

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth/ormauth"
)

func bad() {
	_ = ormauth.PasswordModel(nil, passwords.AccountRecords.Table, passwords.AccountRecords.Email, passwords.AccountRecords.Email)
}
