package invalid

import (
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/challenge"
)

type Other struct{}

var _ = challenge.Revision[recovering.Member](challenge.Revision[Other]{})
