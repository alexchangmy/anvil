package invalid

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/password"
)

func wrong(hash password.Hash) { _ = recovering.ResetRequest{Password: hash} }
