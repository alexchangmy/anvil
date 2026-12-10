package invalid

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/emailverification"
)

func wrong(token emailverification.Token[recovering.Member]) {
	_ = recovering.ResetRequest{Token: token}
}
