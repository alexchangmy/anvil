package invalid

import (
	"anvil.test/consumer/multifactor"
	"github.com/alexchangmy/anvil/auth/mfa"
)

func wrong(code mfa.RecoveryCode) multifactor.TOTPRequest { return multifactor.TOTPRequest{Code: code} }
