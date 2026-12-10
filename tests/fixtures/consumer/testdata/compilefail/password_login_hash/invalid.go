package invalid

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/auth"
)

func bad() {
	_ = auth.PasswordModel[passwords.Account, string]{Hash: func(passwords.Account) string { return "plaintext" }}
}
