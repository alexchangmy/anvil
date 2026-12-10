package compilefail

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
	jobstest "github.com/alexchangmy/anvil/testkit/jobs"
	"testing"
)

func invalid(t *testing.T, dispatcher *jobs.Dispatcher) {
	jobstest.AssertState(t, background.WelcomeJob, dispatcher, jobs.ID[background.RemoveExport]{}, "", jobs.Waiting)
}
