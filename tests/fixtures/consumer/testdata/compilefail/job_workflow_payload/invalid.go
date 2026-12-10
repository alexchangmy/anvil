package invalid

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
)

var _, _ = jobs.NewChain(background.Welcome{})
