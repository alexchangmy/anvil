package compilefail

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/schedule"
)

func invalid(invocation schedule.Invocation) jobs.ID[background.Welcome] {
	return invocation.Occurrence
}
