package invalid

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/emailverification"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

func bad(token emailverification.Token[recovering.Member]) {
	_ = passwordreset.Token[recovering.Member](token)
}
