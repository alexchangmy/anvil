package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

func wrong(token passwordreset.Token[multifactor.Account]) { _ = recovering.ResetRequest{Token: token} }
