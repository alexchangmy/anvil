package compilefail

import (
	"anvil.test/consumer/background"
	"context"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid(dispatcher *jobs.Dispatcher, token jobs.RetryToken) {
	_, _ = background.WelcomeJob.Retry(context.Background(), dispatcher, jobs.ID[background.RemoveExport]{}, "", token)
}
