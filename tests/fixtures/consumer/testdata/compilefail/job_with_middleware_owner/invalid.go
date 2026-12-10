package compilefail

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid() {
	_ = application.JobWith(background.WelcomeJob, func(application.Services) (jobs.Handler[background.RemoveExport], jobs.HandlerOptions[background.RemoveExport], error) {
		return nil, jobs.HandlerOptions[background.RemoveExport]{}, nil
	})
}
