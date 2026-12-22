package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth/ormauth"
)

func bad() {
	_ = ormauth.PasswordModel(nil, passwords.AccountRecords.Table, models.Users.Email, passwords.AccountRecords.Digest)
}
