package compilefail

import (
	"anvil.test/consumer/background"
	"context"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid() {
	var dispatcher *jobs.Dispatcher
	_, _ = background.WelcomeJob.Dispatch(context.Background(), dispatcher, background.RemoveExport{}, jobs.Options[background.Welcome]{})
}
