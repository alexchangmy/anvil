package compilefail

import (
	"anvil.test/consumer/background"
	"context"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/schedule"
)

func invalid(dispatcher *jobs.Dispatcher) {
	_, _ = schedule.JobTarget(dispatcher, background.WelcomeJob, func(context.Context, schedule.Invocation) (background.RemoveExport, error) {
		return background.RemoveExport{}, nil
	})
}
