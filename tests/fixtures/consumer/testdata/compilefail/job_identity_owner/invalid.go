package compilefail

import (
	"anvil.test/consumer/background"
	"context"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid() {
	var dispatcher *jobs.Dispatcher
	_, _ = background.WelcomeJob.Cancel(context.Background(), dispatcher, jobs.ID[background.RemoveExport]{}, "")
}
